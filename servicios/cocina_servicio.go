package servicios

import (
	"time"

	"backend-alimentacion/modelos"
	"backend-alimentacion/repositorios"
)

type CocinaServicio struct {
	repo      *repositorios.CocinaRepositorio
	auditoria *repositorios.AuditoriaRepositorio
}

func NuevoCocinaServicio(repo *repositorios.CocinaRepositorio, auditoria *repositorios.AuditoriaRepositorio) *CocinaServicio {
	return &CocinaServicio{repo: repo, auditoria: auditoria}
}

// ConsolidadoHoy arma el tablero completo de la cocina: totales por tipo de
// comida, desglose por área y el gran total a preparar.
func (s *CocinaServicio) ConsolidadoHoy(empresaID string) (modelos.ConsolidadoDia, error) {
	consolidado := modelos.ConsolidadoDia{
		Fecha:   time.Now().Format("2006-01-02"),
		Totales: []modelos.TotalPorComida{},
	}

	totales, err := s.repo.TotalesDelDia(empresaID)
	if err != nil {
		return consolidado, err
	}

	detalle, err := s.repo.DetalleDelDia(empresaID)
	if err != nil {
		return consolidado, err
	}

	granTotal := 0
	for _, t := range totales {
		granTotal += t.APreparar
	}

	consolidado.Totales = totales
	consolidado.DetallePorArea = detalle
	consolidado.TotalGeneralAPreparar = granTotal
	return consolidado, nil
}

// DetalleHoy alimenta la lista de pedidos despachables de la cocina.
func (s *CocinaServicio) DetalleHoy(empresaID string) ([]modelos.DetalleArea, error) {
	return s.repo.DetalleDelDia(empresaID)
}

func (s *CocinaServicio) RegistrarDespacho(sesion Sesion, registroID string, dto modelos.NuevoDespacho, ip string) error {
	if err := s.repo.RegistrarDespacho(sesion.EmpresaID, registroID, sesion.UsuarioID, dto); err != nil {
		return err
	}

	s.auditoria.Registrar(sesion.EmpresaID, sesion.UsuarioID, "REGISTRAR_DESPACHO", "COCINA",
		map[string]interface{}{
			"registro_id":        registroID,
			"cantidad_entregada": dto.CantidadEntregada,
		}, ip)

	return nil
}
