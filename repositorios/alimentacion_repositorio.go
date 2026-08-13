// Package repositorios es el único lugar del backend que contiene SQL.
// Devuelve modelos de dominio y errores; nunca conoce *gin.Context ni HTTP.
//
// Regla multi-tenant: todo método recibe empresaID como primer argumento y lo
// aplica en el WHERE. Ese filtro es el único aislamiento entre empresas.
package repositorios

import (
	"database/sql"
	"errors"

	"backend-alimentacion/modelos"

	"github.com/lib/pq"
)

type AlimentacionRepositorio struct {
	db *sql.DB
}

func NuevoAlimentacionRepositorio(db *sql.DB) *AlimentacionRepositorio {
	return &AlimentacionRepositorio{db: db}
}

// Crear inserta el pedido en estado PENDIENTE y devuelve la fila resultante ya
// resuelta con los nombres del área y del supervisor.
//
// Un solo viaje a la base: el INSERT ... RETURNING alimenta un CTE que hace los
// JOIN. Así el comprobante muestra lo que quedó guardado —fecha, hora y estado
// los pone PostgreSQL, no el cliente— sin una consulta adicional.
//
// Traduce las violaciones de restricción a errores de dominio: sin esto el
// cliente recibiría un 500 genérico ante un duplicado, que es un caso de uso
// normal (el supervisor envía dos veces el mismo formulario).
func (r *AlimentacionRepositorio) Crear(empresaID, departamentoID, supervisorID string, dto modelos.NuevoRegistro) (modelos.RegistroAlimentacion, error) {
	const consulta = `
		WITH nuevo AS (
			INSERT INTO registros_alimentacion (
				empresa_id, departamento_id, usuario_supervisor_id,
				tipo_comida, cantidad_raciones, incluye_supervisor, observaciones, estado
			) VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7, ''), 'PENDIENTE')
			RETURNING id, departamento_id, usuario_supervisor_id, fecha,
			          tipo_comida, cantidad_raciones, incluye_supervisor,
			          estado, observaciones, creado_en
		)
		SELECT n.id::text, d.nombre, u.nombre_completo,
		       TO_CHAR(n.fecha, 'YYYY-MM-DD'), n.tipo_comida, n.cantidad_raciones,
		       n.incluye_supervisor, n.estado, COALESCE(n.observaciones, ''),
		       TO_CHAR(n.creado_en, 'HH24:MI')
		FROM nuevo n
		JOIN departamentos d ON d.id = n.departamento_id
		JOIN usuarios      u ON u.id = n.usuario_supervisor_id`

	var reg modelos.RegistroAlimentacion
	err := r.db.QueryRow(consulta, empresaID, departamentoID, supervisorID,
		dto.TipoComida, dto.CantidadRaciones, dto.IncluyeSupervisor, dto.Observaciones).
		Scan(&reg.ID, &reg.Departamento, &reg.Supervisor, &reg.Fecha,
			&reg.TipoComida, &reg.CantidadRaciones, &reg.IncluyeSupervisor,
			&reg.Estado, &reg.Observaciones, &reg.CreadoEn)

	var pgErr *pq.Error
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505": // unique_violation
			return reg, modelos.ErrPedidoDuplicado
		case "23503": // foreign_key_violation
			return reg, modelos.ErrAreaInvalida
		}
	}
	return reg, err
}

// Listar devuelve el histórico de la empresa, más reciente primero.
func (r *AlimentacionRepositorio) Listar(empresaID string) ([]modelos.RegistroAlimentacion, error) {
	const consulta = `
		SELECT r.id::text, d.nombre, u.nombre_completo,
		       TO_CHAR(r.fecha, 'YYYY-MM-DD'), r.tipo_comida, r.cantidad_raciones,
		       r.incluye_supervisor, r.estado, COALESCE(r.observaciones, ''),
		       TO_CHAR(r.creado_en, 'HH24:MI')
		FROM registros_alimentacion r
		JOIN departamentos d ON d.id = r.departamento_id
		JOIN usuarios      u ON u.id = r.usuario_supervisor_id
		WHERE r.empresa_id = $1
		ORDER BY r.fecha DESC, r.creado_en DESC
		LIMIT 200`

	return r.consultarRegistros(consulta, empresaID)
}

// ListarPendientes es la bandeja de aprobación de RRHH para el día en curso.
func (r *AlimentacionRepositorio) ListarPendientes(empresaID string) ([]modelos.RegistroAlimentacion, error) {
	const consulta = `
		SELECT r.id::text, d.nombre, u.nombre_completo,
		       TO_CHAR(r.fecha, 'YYYY-MM-DD'), r.tipo_comida, r.cantidad_raciones,
		       r.incluye_supervisor, r.estado, COALESCE(r.observaciones, ''),
		       TO_CHAR(r.creado_en, 'HH24:MI')
		FROM registros_alimentacion r
		JOIN departamentos d ON d.id = r.departamento_id
		JOIN usuarios      u ON u.id = r.usuario_supervisor_id
		WHERE r.empresa_id = $1 AND r.fecha = CURRENT_DATE AND r.estado = 'PENDIENTE'
		ORDER BY d.nombre`

	return r.consultarRegistros(consulta, empresaID)
}

// ListarPorAreaHoy devuelve los pedidos de hoy de un área concreta.
//
// Es lo que ve el supervisor para saber si ya le aprobaron. Filtra por área y
// no por autor: si dos supervisores cubren la misma área, ambos deben ver los
// pedidos de esa área, que es lo que la cocina va a preparar.
func (r *AlimentacionRepositorio) ListarPorAreaHoy(empresaID, departamentoID string) ([]modelos.RegistroAlimentacion, error) {
	const consulta = `
		SELECT r.id::text, d.nombre, u.nombre_completo,
		       TO_CHAR(r.fecha, 'YYYY-MM-DD'), r.tipo_comida, r.cantidad_raciones,
		       r.incluye_supervisor, r.estado, COALESCE(r.observaciones, ''),
		       TO_CHAR(r.creado_en, 'HH24:MI')
		FROM registros_alimentacion r
		JOIN departamentos d ON d.id = r.departamento_id
		JOIN usuarios      u ON u.id = r.usuario_supervisor_id
		WHERE r.empresa_id = $1 AND r.departamento_id = $2 AND r.fecha = CURRENT_DATE
		ORDER BY CASE r.tipo_comida
		         WHEN 'DESAYUNO' THEN 1 WHEN 'ALMUERZO' THEN 2 ELSE 3 END`

	filas, err := r.db.Query(consulta, empresaID, departamentoID)
	if err != nil {
		return nil, err
	}
	defer filas.Close()

	registros := []modelos.RegistroAlimentacion{}
	for filas.Next() {
		var reg modelos.RegistroAlimentacion
		if err := filas.Scan(&reg.ID, &reg.Departamento, &reg.Supervisor, &reg.Fecha,
			&reg.TipoComida, &reg.CantidadRaciones, &reg.IncluyeSupervisor,
			&reg.Estado, &reg.Observaciones, &reg.CreadoEn); err != nil {
			return nil, err
		}
		registros = append(registros, reg)
	}
	return registros, filas.Err()
}

func (r *AlimentacionRepositorio) consultarRegistros(consulta, empresaID string) ([]modelos.RegistroAlimentacion, error) {
	filas, err := r.db.Query(consulta, empresaID)
	if err != nil {
		return nil, err
	}
	defer filas.Close()

	registros := []modelos.RegistroAlimentacion{}
	for filas.Next() {
		var reg modelos.RegistroAlimentacion
		if err := filas.Scan(&reg.ID, &reg.Departamento, &reg.Supervisor, &reg.Fecha,
			&reg.TipoComida, &reg.CantidadRaciones, &reg.IncluyeSupervisor,
			&reg.Estado, &reg.Observaciones, &reg.CreadoEn); err != nil {
			return nil, err
		}
		registros = append(registros, reg)
	}
	return registros, filas.Err()
}

// Decidir aplica la decisión de RRHH y deja la traza en aprobaciones_rrhh,
// todo en una sola sentencia atómica.
//
// El WHERE estado = 'PENDIENTE' hace imposible la doble aprobación sin
// necesidad de bloqueos explícitos: la segunda petición no afecta filas.
// Devuelve ErrEstadoInvalido si el registro existe pero ya fue decidido, y
// ErrNoEncontrado si no existe o es de otra empresa.
func (r *AlimentacionRepositorio) Decidir(empresaID, registroID, usuarioRRHHID string, dto modelos.DecisionRRHH) error {
	const consulta = `
		WITH decidido AS (
			UPDATE registros_alimentacion
			   SET estado            = $1,
			       cantidad_raciones = COALESCE($2, cantidad_raciones),
			       observaciones     = COALESCE(NULLIF($3, ''), observaciones)
			 WHERE id = $4 AND empresa_id = $5 AND estado = 'PENDIENTE'
			RETURNING id
		)
		INSERT INTO aprobaciones_rrhh (
			registro_id, usuario_rrhh_id, decision, cantidad_aprobada, observaciones
		)
		SELECT id, $6, $1, $2, NULLIF($3, '') FROM decidido
		RETURNING id`

	var aprobacionID string
	err := r.db.QueryRow(consulta, dto.Estado, dto.CantidadAprobada, dto.Observaciones,
		registroID, empresaID, usuarioRRHHID).Scan(&aprobacionID)

	if errors.Is(err, sql.ErrNoRows) {
		return r.diagnosticarFalloDecision(empresaID, registroID)
	}
	return err
}

// diagnosticarFalloDecision distingue "no existe" de "ya fue decidido" para
// devolver 404 o 409 según corresponda.
func (r *AlimentacionRepositorio) diagnosticarFalloDecision(empresaID, registroID string) error {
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

// AreaPerteneceAEmpresa evita que un ADMINISTRADOR registre en el área de otro
// tenant pasando un UUID ajeno en el cuerpo de la petición.
func (r *AlimentacionRepositorio) AreaPerteneceAEmpresa(empresaID, departamentoID string) (bool, error) {
	var existe bool
	err := r.db.QueryRow(
		`SELECT EXISTS (SELECT 1 FROM departamentos WHERE id = $1 AND empresa_id = $2 AND activo = TRUE)`,
		departamentoID, empresaID).Scan(&existe)
	return existe, err
}
