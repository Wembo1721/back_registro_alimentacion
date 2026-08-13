package servicios

import (
	"backend-alimentacion/modelos"
	"backend-alimentacion/repositorios"

	"golang.org/x/crypto/bcrypt"
)

// UsuarioServicio concentra las reglas de la gestión de personal.
//
// Las salvaguardas viven aquí y no en los controladores para que valgan igual
// venga la petición de donde venga: dejar el sistema sin administradores no
// debe depender de qué endpoint se llame.
type UsuarioServicio struct {
	repo      *repositorios.UsuarioRepositorio
	auditoria *repositorios.AuditoriaRepositorio
}

func NuevoUsuarioServicio(repo *repositorios.UsuarioRepositorio, auditoria *repositorios.AuditoriaRepositorio) *UsuarioServicio {
	return &UsuarioServicio{repo: repo, auditoria: auditoria}
}

func (s *UsuarioServicio) Listar(empresaID string) ([]modelos.Usuario, error) {
	return s.repo.Listar(empresaID)
}

// Crear da de alta a un usuario aplicando las mismas reglas que el resto de
// operaciones. Lo usan POST /usuarios y POST /auth/registro.
func (s *UsuarioServicio) Crear(sesion Sesion, dto modelos.NuevoUsuario, ip string) (string, error) {
	for _, rol := range dto.Roles {
		if err := s.validarRolAsignable(sesion, rol); err != nil {
			return "", err
		}
		if rol == modelos.RolSupervisor && dto.DepartamentoID == "" {
			return "", modelos.ErrSupervisorSinArea
		}
	}

	if dto.DepartamentoID != "" {
		if err := s.validarArea(sesion.EmpresaID, dto.DepartamentoID); err != nil {
			return "", err
		}
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(dto.Contrasena), 12)
	if err != nil {
		return "", err
	}

	usuarioID, err := s.repo.Crear(sesion.EmpresaID, dto, string(hash))
	if err != nil {
		return "", err
	}

	s.auditoria.Registrar(sesion.EmpresaID, sesion.UsuarioID, "CREAR_USUARIO", "USUARIOS",
		map[string]interface{}{
			"usuario_creado": usuarioID,
			"correo":         dto.CorreoElectronico,
			"roles":          dto.Roles,
		}, ip)

	return usuarioID, nil
}

// Modificar cambia el rol y/o el área de un usuario.
//
// El cambio de rol sobre uno mismo está prohibido: para ceder la
// administración existe Delegar, que obliga a nombrar sucesor. Cambiarse el
// área a uno mismo sí es inofensivo y se permite.
func (s *UsuarioServicio) Modificar(sesion Sesion, usuarioID string, dto modelos.CambioUsuario, ip string) error {
	objetivo, err := s.repo.Obtener(sesion.EmpresaID, usuarioID)
	if err != nil {
		return err
	}

	if dto.Rol != nil {
		if usuarioID == sesion.UsuarioID {
			return modelos.ErrOperacionSobreSiMismo
		}
		if err := s.validarRolAsignable(sesion, *dto.Rol); err != nil {
			return err
		}
		// Degradar al último administrador activo deja la empresa sin gestión.
		if esAdministrador(objetivo.Roles) && *dto.Rol != modelos.RolAdmin && *dto.Rol != modelos.RolSuperadmin {
			if err := s.exigirOtroAdministrador(sesion.EmpresaID, usuarioID); err != nil {
				return err
			}
		}
		// Un supervisor sin área no puede registrar: se exige que la tenga o
		// que llegue en la misma petición.
		if *dto.Rol == modelos.RolSupervisor {
			areaFinal := objetivo.DepartamentoID
			if dto.DepartamentoID != nil {
				areaFinal = *dto.DepartamentoID
			}
			if areaFinal == "" {
				return modelos.ErrSupervisorSinArea
			}
		}
	}

	if dto.DepartamentoID != nil && *dto.DepartamentoID != "" {
		if err := s.validarArea(sesion.EmpresaID, *dto.DepartamentoID); err != nil {
			return err
		}
	}

	// El área primero: si el rol pasa a SUPERVISOR, debe encontrarla ya puesta.
	if dto.DepartamentoID != nil {
		if err := s.repo.CambiarArea(sesion.EmpresaID, usuarioID, *dto.DepartamentoID); err != nil {
			return err
		}
	}
	if dto.Rol != nil {
		if err := s.repo.ReemplazarRol(sesion.EmpresaID, usuarioID, *dto.Rol); err != nil {
			return err
		}
	}

	s.auditoria.Registrar(sesion.EmpresaID, sesion.UsuarioID, "MODIFICAR_USUARIO", "USUARIOS",
		map[string]interface{}{
			"usuario_modificado": usuarioID,
			"rol":                dto.Rol,
			"departamento_id":    dto.DepartamentoID,
		}, ip)

	return nil
}

// CambiarEstado activa o desactiva una cuenta.
func (s *UsuarioServicio) CambiarEstado(sesion Sesion, usuarioID string, activo bool, ip string) error {
	if !activo {
		if usuarioID == sesion.UsuarioID {
			return modelos.ErrOperacionSobreSiMismo
		}
		objetivo, err := s.repo.Obtener(sesion.EmpresaID, usuarioID)
		if err != nil {
			return err
		}
		if esAdministrador(objetivo.Roles) {
			if err := s.exigirOtroAdministrador(sesion.EmpresaID, usuarioID); err != nil {
				return err
			}
		}
	}

	if err := s.repo.CambiarEstado(sesion.EmpresaID, usuarioID, activo); err != nil {
		return err
	}

	accion := "DESACTIVAR_USUARIO"
	if activo {
		accion = "ACTIVAR_USUARIO"
	}
	s.auditoria.Registrar(sesion.EmpresaID, sesion.UsuarioID, accion, "USUARIOS",
		map[string]interface{}{"usuario_afectado": usuarioID}, ip)

	return nil
}

// Eliminar borra al usuario definitivamente, solo si no dejó historial.
func (s *UsuarioServicio) Eliminar(sesion Sesion, usuarioID, ip string) error {
	if usuarioID == sesion.UsuarioID {
		return modelos.ErrOperacionSobreSiMismo
	}

	objetivo, err := s.repo.Obtener(sesion.EmpresaID, usuarioID)
	if err != nil {
		return err
	}

	if esAdministrador(objetivo.Roles) {
		if err := s.exigirOtroAdministrador(sesion.EmpresaID, usuarioID); err != nil {
			return err
		}
	}

	// Se comprueba antes de intentar el DELETE para devolver un mensaje que
	// explique qué hacer, en lugar de un error de clave foránea de PostgreSQL.
	tieneHistorial, err := s.repo.TieneHistorial(usuarioID)
	if err != nil {
		return err
	}
	if tieneHistorial {
		return modelos.ErrUsuarioConHistorial
	}

	if err := s.repo.Eliminar(sesion.EmpresaID, usuarioID); err != nil {
		return err
	}

	s.auditoria.Registrar(sesion.EmpresaID, sesion.UsuarioID, "ELIMINAR_USUARIO", "USUARIOS",
		map[string]interface{}{
			"usuario_eliminado": usuarioID,
			"correo":            objetivo.CorreoElectronico,
		}, ip)

	return nil
}

// Delegar traspasa la administración.
//
// Devuelve true si el administrador actual renunció, para que el controlador
// avise a la app de que debe cerrar la sesión: su token seguirá diciendo
// ADMINISTRADOR hasta 15 minutos, pero el backend ya no se lo reconoce.
func (s *UsuarioServicio) Delegar(sesion Sesion, destinoID string, dto modelos.Delegacion, ip string) (bool, error) {
	if destinoID == sesion.UsuarioID {
		return false, modelos.ErrOperacionSobreSiMismo
	}

	destino, err := s.repo.Obtener(sesion.EmpresaID, destinoID)
	if err != nil {
		return false, err
	}
	if !destino.Activo {
		return false, modelos.ErrUsuarioInactivo
	}

	rolSaliente := dto.RolSaliente
	if dto.Renunciar {
		if rolSaliente == "" {
			rolSaliente = modelos.RolRRHH
		}
		if err := s.validarRolAsignable(sesion, rolSaliente); err != nil {
			return false, err
		}
		// Quien renuncia y se queda como supervisor necesita área propia.
		if rolSaliente == modelos.RolSupervisor && sesion.DepartamentoID == "" {
			return false, modelos.ErrSupervisorSinArea
		}
	}

	if err := s.repo.Delegar(sesion.EmpresaID, destinoID, sesion.UsuarioID, rolSaliente, dto.Renunciar); err != nil {
		return false, err
	}

	s.auditoria.Registrar(sesion.EmpresaID, sesion.UsuarioID, "DELEGAR_ADMINISTRACION", "USUARIOS",
		map[string]interface{}{
			"nuevo_administrador": destinoID,
			"correo_destino":      destino.CorreoElectronico,
			"renuncio":            dto.Renunciar,
			"rol_saliente":        rolSaliente,
		}, ip)

	return dto.Renunciar, nil
}

// --- reglas compartidas ---

// exigirOtroAdministrador falla si, excluyendo a usuarioID, no queda ningún
// administrador activo en la empresa.
func (s *UsuarioServicio) exigirOtroAdministrador(empresaID, usuarioID string) error {
	restantes, err := s.repo.ContarAdministradoresActivos(empresaID, usuarioID)
	if err != nil {
		return err
	}
	if restantes == 0 {
		return modelos.ErrUltimoAdministrador
	}
	return nil
}

// validarRolAsignable comprueba que el rol exista y que quien lo asigna tenga
// nivel suficiente.
func (s *UsuarioServicio) validarRolAsignable(sesion Sesion, rol string) error {
	if rol == modelos.RolSuperadmin && !sesion.TieneRol(modelos.RolSuperadmin) {
		return modelos.ErrEscaladaPrivilegios
	}
	existe, err := s.repo.RolExiste(rol)
	if err != nil {
		return err
	}
	if !existe {
		return modelos.ErrRolInexistente
	}
	return nil
}

func (s *UsuarioServicio) validarArea(empresaID, departamentoID string) error {
	pertenece, err := s.repo.AreaPerteneceAEmpresa(empresaID, departamentoID)
	if err != nil {
		return err
	}
	if !pertenece {
		return modelos.ErrAreaInvalida
	}
	return nil
}

func esAdministrador(roles []string) bool {
	for _, r := range roles {
		if r == modelos.RolAdmin || r == modelos.RolSuperadmin {
			return true
		}
	}
	return false
}
