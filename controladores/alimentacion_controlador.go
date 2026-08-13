package controladores

import (
	"net/http"

	"backend-alimentacion/modelos"
	"backend-alimentacion/servicios"

	"github.com/gin-gonic/gin"
)

type AlimentacionControlador struct {
	servicio *servicios.AlimentacionServicio
}

func NuevoAlimentacionControlador(servicio *servicios.AlimentacionServicio) *AlimentacionControlador {
	return &AlimentacionControlador{servicio: servicio}
}

// RegistrarRaciones — POST /api/v1/alimentacion
//
// El área sale del token. Si el cliente envía departamento_id y su rol no lo
// autoriza, se ignora silenciosamente y se usa la suya.
func (ac *AlimentacionControlador) RegistrarRaciones(c *gin.Context) {
	var dto modelos.NuevoRegistro
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos de solicitud inválidos: " + err.Error()})
		return
	}

	registro, err := ac.servicio.Registrar(sesionDe(c), dto, c.ClientIP())
	if err != nil {
		responderError(c, "REGISTRAR_RACIONES", err)
		return
	}

	// Se devuelve la fila guardada, no un eco de lo enviado: la app construye
	// el comprobante con la fecha, la hora y el estado que puso PostgreSQL.
	c.JSON(http.StatusCreated, gin.H{
		"mensaje":  "Pedido registrado correctamente",
		"registro": registro,
	})
}

// ListarRegistros — GET /api/v1/alimentacion
func (ac *AlimentacionControlador) ListarRegistros(c *gin.Context) {
	registros, err := ac.servicio.Listar(c.GetString("empresa_id"))
	if err != nil {
		responderError(c, "LISTAR_REGISTROS", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"registros": registros})
}

// MisPedidosHoy — GET /api/v1/alimentacion/mis-pedidos
//
// Los pedidos de hoy del área del usuario, para que el supervisor compruebe si
// ya se los aprobaron.
func (ac *AlimentacionControlador) MisPedidosHoy(c *gin.Context) {
	registros, err := ac.servicio.MisPedidosHoy(sesionDe(c), c.Query("departamento_id"))
	if err != nil {
		responderError(c, "MIS_PEDIDOS", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"registros": registros})
}

// ListarPendientes — GET /api/v1/alimentacion/pendientes
// Bandeja de aprobación de RRHH para el día en curso.
func (ac *AlimentacionControlador) ListarPendientes(c *gin.Context) {
	registros, err := ac.servicio.ListarPendientes(c.GetString("empresa_id"))
	if err != nil {
		responderError(c, "LISTAR_PENDIENTES", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"registros": registros})
}

// CambiarEstado — PATCH /api/v1/alimentacion/:id/estado
// Aprueba o rechaza dejando traza en aprobaciones_rrhh.
func (ac *AlimentacionControlador) CambiarEstado(c *gin.Context) {
	var dto modelos.DecisionRRHH
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "El estado debe ser 'APROBADO' o 'RECHAZADO'"})
		return
	}

	if err := ac.servicio.Decidir(sesionDe(c), c.Param("id"), dto, c.ClientIP()); err != nil {
		responderError(c, "CAMBIAR_ESTADO", err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"mensaje": "Estado del registro actualizado a " + dto.Estado})
}
