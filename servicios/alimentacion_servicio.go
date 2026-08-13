// Package servicios contiene las reglas de negocio.
// Depende de repositorios; no conoce HTTP, gin ni SQL.
package servicios

import (
	"backend-alimentacion/modelos"
	"backend-alimentacion/repositorios"
)

// Sesion son los datos del usuario autenticado que el servicio necesita.
// Los extrae el controlador del token; el servicio nunca los recibe del cuerpo
// de la petición.
type Sesion struct {
	UsuarioID      string
	EmpresaID      string
	DepartamentoID string
	Roles          []string
}

func (s Sesion) TieneRol(rol string) bool {
	for _, r := range s.Roles {
		if r == rol {
			return true
		}
	}
	return false
}

// puedeRegistrarEnOtraArea: solo RRHH y administradores registran para áreas
// ajenas. Un supervisor queda confinado a la suya.
func (s Sesion) puedeRegistrarEnOtraArea() bool {
	return s.TieneRol("RECURSOS_HUMANOS") || s.TieneRol("ADMINISTRADOR") || s.TieneRol("SUPERADMIN_SAAS")
}

type AlimentacionServicio struct {
	repo      *repositorios.AlimentacionRepositorio
	auditoria *repositorios.AuditoriaRepositorio
}

func NuevoAlimentacionServicio(repo *repositorios.AlimentacionRepositorio, auditoria *repositorios.AuditoriaRepositorio) *AlimentacionServicio {
	return &AlimentacionServicio{repo: repo, auditoria: auditoria}
}

// Registrar crea el pedido resolviendo primero a qué área pertenece.
//
// El área NO se toma del cuerpo de la petición salvo que el rol lo autorice:
// de lo contrario cualquier supervisor podría registrar raciones a nombre de
// otra área con solo cambiar un UUID en el JSON.
func (s *AlimentacionServicio) Registrar(sesion Sesion, dto modelos.NuevoRegistro, ip string) (modelos.RegistroAlimentacion, error) {
	areaDestino, err := s.resolverArea(sesion, dto.DepartamentoID)
	if err != nil {
		return modelos.RegistroAlimentacion{}, err
	}

	registro, err := s.repo.Crear(sesion.EmpresaID, areaDestino, sesion.UsuarioID, dto)
	if err != nil {
		return registro, err
	}

	s.auditoria.Registrar(sesion.EmpresaID, sesion.UsuarioID, "REGISTRAR_RACIONES", "ALIMENTACION",
		map[string]interface{}{
			"departamento_id":    areaDestino,
			"tipo_comida":        dto.TipoComida,
			"cantidad_raciones":  dto.CantidadRaciones,
			"incluye_supervisor": dto.IncluyeSupervisor,
			"registro_id":        registro.ID,
		}, ip)

	return registro, nil
}

func (s *AlimentacionServicio) resolverArea(sesion Sesion, areaSolicitada string) (string, error) {
	// Un rol autorizado puede registrar para otra área, previa validación de
	// que esa área pertenece a su misma empresa.
	if areaSolicitada != "" && areaSolicitada != sesion.DepartamentoID {
		if !sesion.puedeRegistrarEnOtraArea() {
			if sesion.DepartamentoID == "" {
				return "", modelos.ErrSinArea
			}
			return sesion.DepartamentoID, nil // se ignora el área enviada
		}

		pertenece, err := s.repo.AreaPerteneceAEmpresa(sesion.EmpresaID, areaSolicitada)
		if err != nil {
			return "", err
		}
		if !pertenece {
			return "", modelos.ErrAreaInvalida
		}
		return areaSolicitada, nil
	}

	if sesion.DepartamentoID == "" {
		return "", modelos.ErrSinArea
	}
	return sesion.DepartamentoID, nil
}

// MisPedidosHoy devuelve los pedidos del día del área del usuario.
//
// Reutiliza resolverArea, de modo que el supervisor solo puede consultar la
// suya y RRHH o administración pueden indicar otra de su empresa: la misma
// regla que rige el registro, sin una segunda interpretación que se desvíe.
func (s *AlimentacionServicio) MisPedidosHoy(sesion Sesion, departamentoID string) ([]modelos.RegistroAlimentacion, error) {
	area, err := s.resolverArea(sesion, departamentoID)
	if err != nil {
		return nil, err
	}
	return s.repo.ListarPorAreaHoy(sesion.EmpresaID, area)
}

func (s *AlimentacionServicio) Listar(empresaID string) ([]modelos.RegistroAlimentacion, error) {
	return s.repo.Listar(empresaID)
}

func (s *AlimentacionServicio) ListarPendientes(empresaID string) ([]modelos.RegistroAlimentacion, error) {
	return s.repo.ListarPendientes(empresaID)
}

// Decidir aplica la aprobación o el rechazo de RRHH dejando traza.
func (s *AlimentacionServicio) Decidir(sesion Sesion, registroID string, dto modelos.DecisionRRHH, ip string) error {
	if err := s.repo.Decidir(sesion.EmpresaID, registroID, sesion.UsuarioID, dto); err != nil {
		return err
	}

	s.auditoria.Registrar(sesion.EmpresaID, sesion.UsuarioID, "DECIDIR_"+dto.Estado, "ALIMENTACION",
		map[string]interface{}{
			"registro_id":       registroID,
			"cantidad_aprobada": dto.CantidadAprobada,
		}, ip)

	return nil
}
