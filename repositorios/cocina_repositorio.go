package repositorios

import (
	"database/sql"
	"errors"

	"backend-alimentacion/modelos"
)

type CocinaRepositorio struct {
	db *sql.DB
}

func NuevoCocinaRepositorio(db *sql.DB) *CocinaRepositorio {
	return &CocinaRepositorio{db: db}
}

// TotalesDelDia agrega las raciones del día por tipo de comida.
//
// Este es el número que la cocina necesita para producir. Se separa
// "a preparar" (APROBADO + ENTREGADO, ya autorizado) de "por aprobar"
// (PENDIENTE, todavía puede sumarse), porque cocinar contra el total sin
// distinguir genera exactamente el desperdicio que el sistema busca evitar.
func (r *CocinaRepositorio) TotalesDelDia(empresaID string) ([]modelos.TotalPorComida, error) {
	const consulta = `
		SELECT r.tipo_comida,
		       COALESCE(SUM(r.cantidad_raciones) FILTER (WHERE r.estado IN ('APROBADO','ENTREGADO')), 0),
		       COALESCE(SUM(r.cantidad_raciones) FILTER (WHERE r.estado = 'PENDIENTE'), 0),
		       COALESCE(SUM(r.cantidad_raciones) FILTER (WHERE r.estado = 'ENTREGADO'), 0),
		       COUNT(DISTINCT r.departamento_id)
		FROM registros_alimentacion r
		WHERE r.empresa_id = $1 AND r.fecha = CURRENT_DATE
		GROUP BY r.tipo_comida
		ORDER BY CASE r.tipo_comida
		         WHEN 'DESAYUNO' THEN 1 WHEN 'ALMUERZO' THEN 2 ELSE 3 END`

	filas, err := r.db.Query(consulta, empresaID)
	if err != nil {
		return nil, err
	}
	defer filas.Close()

	totales := []modelos.TotalPorComida{}
	for filas.Next() {
		var t modelos.TotalPorComida
		if err := filas.Scan(&t.TipoComida, &t.APreparar, &t.PorAprobar, &t.Entregadas, &t.Areas); err != nil {
			return nil, err
		}
		totales = append(totales, t)
	}
	return totales, filas.Err()
}

// DetalleDelDia es el desglose por área que acompaña a los totales.
func (r *CocinaRepositorio) DetalleDelDia(empresaID string) ([]modelos.DetalleArea, error) {
	const consulta = `
		SELECT r.id::text, d.nombre, r.tipo_comida, r.cantidad_raciones,
		       r.estado, COALESCE(r.observaciones, '')
		FROM registros_alimentacion r
		JOIN departamentos d ON d.id = r.departamento_id
		WHERE r.empresa_id = $1 AND r.fecha = CURRENT_DATE
		ORDER BY d.nombre, r.tipo_comida`

	filas, err := r.db.Query(consulta, empresaID)
	if err != nil {
		return nil, err
	}
	defer filas.Close()

	detalle := []modelos.DetalleArea{}
	for filas.Next() {
		var d modelos.DetalleArea
		if err := filas.Scan(&d.ID, &d.Departamento, &d.TipoComida,
			&d.CantidadRaciones, &d.Estado, &d.Observaciones); err != nil {
			return nil, err
		}
		detalle = append(detalle, d)
	}
	return detalle, filas.Err()
}

// RegistrarDespacho marca el pedido como ENTREGADO y guarda la entrega real.
//
// La transición solo se permite desde APROBADO: despachar un pedido RECHAZADO
// o ya entregado no afecta filas y devuelve el error de dominio correspondiente.
// Si CantidadEntregada llega en cero se asume la cantidad aprobada.
func (r *CocinaRepositorio) RegistrarDespacho(empresaID, registroID, chefID string, dto modelos.NuevoDespacho) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // no-op tras un Commit exitoso

	var cantidadAprobada int
	err = tx.QueryRow(`
		UPDATE registros_alimentacion
		   SET estado = 'ENTREGADO'
		 WHERE id = $1 AND empresa_id = $2 AND estado = 'APROBADO'
		RETURNING cantidad_raciones`, registroID, empresaID).Scan(&cantidadAprobada)

	if errors.Is(err, sql.ErrNoRows) {
		return r.diagnosticarFalloDespacho(empresaID, registroID)
	}
	if err != nil {
		return err
	}

	cantidad := dto.CantidadEntregada
	if cantidad <= 0 {
		cantidad = cantidadAprobada
	}

	var temperatura interface{}
	if dto.TemperaturaServicioC != 0 {
		temperatura = dto.TemperaturaServicioC
	}

	if _, err := tx.Exec(`
		INSERT INTO despachos_alimentacion (
			registro_id, usuario_chef_id, cantidad_entregada,
			temperatura_servicio_c, observaciones
		) VALUES ($1, $2, $3, $4, NULLIF($5, ''))`,
		registroID, chefID, cantidad, temperatura, dto.Observaciones); err != nil {
		return err
	}

	return tx.Commit()
}

func (r *CocinaRepositorio) diagnosticarFalloDespacho(empresaID, registroID string) error {
	var estado string
	err := r.db.QueryRow(
		`SELECT estado FROM registros_alimentacion WHERE id = $1 AND empresa_id = $2`,
		registroID, empresaID).Scan(&estado)

	if errors.Is(err, sql.ErrNoRows) {
		return modelos.ErrNoEncontrado
	}
	if err != nil {
		return err
	}
	return modelos.ErrEstadoInvalido
}
