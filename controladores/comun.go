// Package controladores es la capa HTTP: enlaza y valida la entrada, delega en
// los servicios y traduce errores de dominio a códigos de estado.
// No contiene SQL ni reglas de negocio.
package controladores

import (
	"errors"
	"log"
	"net/http"

	"backend-alimentacion/modelos"
	"backend-alimentacion/servicios"

	"github.com/gin-gonic/gin"
)

// sesionDe construye la sesión a partir de los claims que dejó el middleware.
// Nunca lee identidad del cuerpo de la petición.
func sesionDe(c *gin.Context) servicios.Sesion {
	roles, _ := c.Get("roles")
	listaRoles, _ := roles.([]string)

	return servicios.Sesion{
		UsuarioID:      c.GetString("usuario_id"),
		EmpresaID:      c.GetString("empresa_id"),
		DepartamentoID: c.GetString("departamento_id"),
		Roles:          listaRoles,
	}
}

// tieneRol indica si la sesión posee el rol indicado.
func tieneRol(c *gin.Context, rol string) bool {
	valor, existe := c.Get("roles")
	if !existe {
		return false
	}
	roles, _ := valor.([]string)
	for _, r := range roles {
		if r == rol {
			return true
		}
	}
	return false
}

// responderError traduce errores de dominio a HTTP.
//
// Los errores no reconocidos se registran completos en el servidor y se
// devuelven genéricos al cliente: propagar err.Error() de PostgreSQL filtra
// nombres de tablas y columnas a cualquiera que provoque un fallo.
func responderError(c *gin.Context, contexto string, err error) {
	switch {
	case errors.Is(err, modelos.ErrSinArea):
		c.JSON(http.StatusConflict, gin.H{
			"error": "No tiene un área asignada. Solicite al administrador que le asigne una para poder registrar.",
		})
	case errors.Is(err, modelos.ErrAreaInvalida):
		c.JSON(http.StatusBadRequest, gin.H{"error": modelos.ErrAreaInvalida.Error()})
	case errors.Is(err, modelos.ErrPedidoDuplicado):
		c.JSON(http.StatusConflict, gin.H{"error": modelos.ErrPedidoDuplicado.Error()})
	case errors.Is(err, modelos.ErrNoEncontrado):
		c.JSON(http.StatusNotFound, gin.H{"error": modelos.ErrNoEncontrado.Error()})
	case errors.Is(err, modelos.ErrEstadoInvalido):
		c.JSON(http.StatusConflict, gin.H{"error": modelos.ErrEstadoInvalido.Error()})

	// --- Gestión de usuarios ---
	case errors.Is(err, modelos.ErrUltimoAdministrador),
		errors.Is(err, modelos.ErrOperacionSobreSiMismo),
		errors.Is(err, modelos.ErrUsuarioConHistorial),
		errors.Is(err, modelos.ErrCorreoDuplicado),
		errors.Is(err, modelos.ErrUsuarioInactivo):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})

	case errors.Is(err, modelos.ErrEscaladaPrivilegios):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})

	case errors.Is(err, modelos.ErrRolInexistente),
		errors.Is(err, modelos.ErrSupervisorSinArea):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		log.Printf("[ERROR %s]: %v", contexto, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error interno del servidor"})
	}
}
