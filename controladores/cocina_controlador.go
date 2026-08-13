package controladores

import (
	"net/http"

	"backend-alimentacion/modelos"
	"backend-alimentacion/servicios"

	"github.com/gin-gonic/gin"
)

type CocinaControlador struct {
	servicio *servicios.CocinaServicio
}

func NuevoCocinaControlador(servicio *servicios.CocinaServicio) *CocinaControlador {
	return &CocinaControlador{servicio: servicio}
}

// ObtenerConsolidadoHoy — GET /api/v1/cocina/consolidado-hoy
//
// Respuesta principal del tablero de cocina: cuántas raciones preparar hoy,
// por tipo de comida, con el desglose por área.
func (cc *CocinaControlador) ObtenerConsolidadoHoy(c *gin.Context) {
	consolidado, err := cc.servicio.ConsolidadoHoy(c.GetString("empresa_id"))
	if err != nil {
		responderError(c, "CONSOLIDADO_COCINA", err)
		return
	}
	c.JSON(http.StatusOK, consolidado)
}

// ObtenerResumenHoy — GET /api/v1/cocina/resumen-hoy
//
// Lista plana de los pedidos del día. Se mantiene con su contrato original
// (array JSON) porque la app Flutter ya lo consume.
func (cc *CocinaControlador) ObtenerResumenHoy(c *gin.Context) {
	detalle, err := cc.servicio.DetalleHoy(c.GetString("empresa_id"))
	if err != nil {
		responderError(c, "RESUMEN_COCINA", err)
		return
	}
	c.JSON(http.StatusOK, detalle)
}

// RegistrarDespacho — POST /api/v1/cocina/despacho/:id
// Solo procede sobre pedidos en estado APROBADO.
func (cc *CocinaControlador) RegistrarDespacho(c *gin.Context) {
	var dto modelos.NuevoDespacho
	// El cuerpo es opcional: sin él se despacha la cantidad aprobada.
	_ = c.ShouldBindJSON(&dto)

	if err := cc.servicio.RegistrarDespacho(sesionDe(c), c.Param("id"), dto, c.ClientIP()); err != nil {
		responderError(c, "REGISTRAR_DESPACHO", err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"mensaje": "Despacho registrado correctamente"})
}
