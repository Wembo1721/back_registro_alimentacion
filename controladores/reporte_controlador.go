package controladores

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ReporteControlador struct {
	DB *sql.DB
}

type ConsolidadoDepartamento struct {
	Departamento  string `json:"departamento"`
	TotalRaciones int    `json:"total_raciones"`
	Aprobadas     int    `json:"aprobadas"`
	Entregadas    int    `json:"entregadas"`
	Rechazadas    int    `json:"rechazadas"`
}

type EventoAuditoria struct {
	ID       string `json:"id"`
	Usuario  string `json:"usuario"`
	Accion   string `json:"accion"`
	Modulo   string `json:"modulo"`
	CreadoEn string `json:"creado_en"`
}

// ConsolidadoPorDepartamento genera la métrica acumulada para reportes
func (rc *ReporteControlador) ConsolidadoPorDepartamento(c *gin.Context) {
	empresaID := c.GetString("empresa_id")
	fechaInicio := c.DefaultQuery("fecha_inicio", "2026-01-01")
	fechaFin := c.DefaultQuery("fecha_fin", "2026-12-31")

	query := `
		SELECT 
			d.nombre AS departamento,
			COALESCE(SUM(r.cantidad_raciones), 0) AS total_raciones,
			COALESCE(SUM(CASE WHEN r.estado = 'APROBADO' THEN r.cantidad_raciones ELSE 0 END), 0) AS aprobadas,
			COALESCE(SUM(CASE WHEN r.estado = 'ENTREGADO' THEN r.cantidad_raciones ELSE 0 END), 0) AS entregadas,
			COALESCE(SUM(CASE WHEN r.estado = 'RECHAZADO' THEN r.cantidad_raciones ELSE 0 END), 0) AS rechazadas
		FROM departamentos d
		LEFT JOIN registros_alimentacion r ON d.id = r.departamento_id AND r.fecha BETWEEN $1 AND $2
		WHERE d.empresa_id = $3
		GROUP BY d.nombre
		ORDER BY total_raciones DESC`

	rows, err := rc.DB.Query(query, fechaInicio, fechaFin, empresaID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al consultar consolidado"})
		return
	}
	defer rows.Close()

	reporte := []ConsolidadoDepartamento{}
	for rows.Next() {
		var cd ConsolidadoDepartamento
		rows.Scan(&cd.Departamento, &cd.TotalRaciones, &cd.Aprobadas, &cd.Entregadas, &cd.Rechazadas)
		reporte = append(reporte, cd)
	}

	c.JSON(http.StatusOK, gin.H{
		"rango": gin.H{"inicio": fechaInicio, "fin": fechaFin},
		"datos": reporte,
	})
}

// ListarAuditoria retorna el historial de acciones dentro del tenant
func (rc *ReporteControlador) ListarAuditoria(c *gin.Context) {
	empresaID := c.GetString("empresa_id")

	query := `
		SELECT a.id, COALESCE(u.correo_electronico, 'SISTEMA'), a.accion, a.modulo, TO_CHAR(a.creado_en, 'YYYY-MM-DD HH24:MI:SS')
		FROM auditoria_eventos a
		LEFT JOIN usuarios u ON a.usuario_id = u.id
		WHERE a.empresa_id = $1
		ORDER BY a.creado_en DESC
		LIMIT 50`

	rows, err := rc.DB.Query(query, empresaID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al consultar auditoría"})
		return
	}
	defer rows.Close()

	eventos := []EventoAuditoria{}
	for rows.Next() {
		var ea EventoAuditoria
		rows.Scan(&ea.ID, &ea.Usuario, &ea.Accion, &ea.Modulo, &ea.CreadoEn)
		eventos = append(eventos, ea)
	}

	c.JSON(http.StatusOK, gin.H{"auditoria": eventos})
}
