package controladores

import (
	"net/http"

	"backend-alimentacion/modelos"
	"backend-alimentacion/servicios"

	"github.com/gin-gonic/gin"
)

type UsuarioControlador struct {
	servicio *servicios.UsuarioServicio
}

func NuevoUsuarioControlador(servicio *servicios.UsuarioServicio) *UsuarioControlador {
	return &UsuarioControlador{servicio: servicio}
}

// ListarUsuarios — GET /api/v1/usuarios
func (uc *UsuarioControlador) ListarUsuarios(c *gin.Context) {
	usuarios, err := uc.servicio.Listar(c.GetString("empresa_id"))
	if err != nil {
		responderError(c, "LISTAR_USUARIOS", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"usuarios": usuarios})
}

// CrearUsuario — POST /api/v1/usuarios
func (uc *UsuarioControlador) CrearUsuario(c *gin.Context) {
	var dto modelos.NuevoUsuario
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos: " + err.Error()})
		return
	}

	id, err := uc.servicio.Crear(sesionDe(c), dto, c.ClientIP())
	if err != nil {
		responderError(c, "CREAR_USUARIO", err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"id": id, "mensaje": "Usuario creado exitosamente"})
}

// ModificarUsuario — PATCH /api/v1/usuarios/:id
// Cambia el rol y/o el área.
func (uc *UsuarioControlador) ModificarUsuario(c *gin.Context) {
	var dto modelos.CambioUsuario
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos: " + err.Error()})
		return
	}
	if dto.Rol == nil && dto.DepartamentoID == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Indique el rol o el área a modificar"})
		return
	}

	if err := uc.servicio.Modificar(sesionDe(c), c.Param("id"), dto, c.ClientIP()); err != nil {
		responderError(c, "MODIFICAR_USUARIO", err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"mensaje": "Usuario actualizado"})
}

// CambiarEstadoUsuario — PATCH /api/v1/usuarios/:id/estado
func (uc *UsuarioControlador) CambiarEstadoUsuario(c *gin.Context) {
	var dto modelos.CambioEstadoUsuario
	if err := c.ShouldBindJSON(&dto); err != nil || dto.Activo == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Indique el estado con el campo 'activo'"})
		return
	}

	if err := uc.servicio.CambiarEstado(sesionDe(c), c.Param("id"), *dto.Activo, c.ClientIP()); err != nil {
		responderError(c, "CAMBIAR_ESTADO_USUARIO", err)
		return
	}

	mensaje := "Usuario desactivado"
	if *dto.Activo {
		mensaje = "Usuario activado"
	}
	c.JSON(http.StatusOK, gin.H{"mensaje": mensaje})
}

// EliminarUsuario — DELETE /api/v1/usuarios/:id
func (uc *UsuarioControlador) EliminarUsuario(c *gin.Context) {
	if err := uc.servicio.Eliminar(sesionDe(c), c.Param("id"), c.ClientIP()); err != nil {
		responderError(c, "ELIMINAR_USUARIO", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"mensaje": "Usuario eliminado definitivamente"})
}

// DelegarAdministracion — POST /api/v1/usuarios/:id/delegar
//
// Responde con sesion_finalizada para que la app cierre sesión cuando el
// administrador renuncia: su token sigue siendo válido pero ya no le
// corresponde el rol.
func (uc *UsuarioControlador) DelegarAdministracion(c *gin.Context) {
	var dto modelos.Delegacion
	_ = c.ShouldBindJSON(&dto) // cuerpo opcional: sin él solo concede el rol

	renuncio, err := uc.servicio.Delegar(sesionDe(c), c.Param("id"), dto, c.ClientIP())
	if err != nil {
		responderError(c, "DELEGAR_ADMINISTRACION", err)
		return
	}

	mensaje := "Administración delegada correctamente"
	if renuncio {
		mensaje = "Administración transferida. Su sesión administrativa ha terminado."
	}
	c.JSON(http.StatusOK, gin.H{"mensaje": mensaje, "sesion_finalizada": renuncio})
}
