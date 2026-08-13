package controladores

import (
	"database/sql"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type DepartamentoControlador struct {
	DB *sql.DB
}

func NewDepartamentoControlador(db *sql.DB) *DepartamentoControlador {
	return &DepartamentoControlador{DB: db}
}

type DepartamentoDTO struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
}

// ListarDepartamentos retorna los departamentos activos pertenecientes a la empresa del usuario
func (dc *DepartamentoControlador) ListarDepartamentos(c *gin.Context) {
	empresaID := c.GetString("empresa_id")

	query := `
		SELECT id::text, nombre 
		FROM departamentos 
		WHERE empresa_id = $1 AND activo = TRUE 
		ORDER BY nombre ASC`

	rows, err := dc.DB.Query(query, empresaID)
	if err != nil {
		log.Printf("[ERROR LISTAR DEPARTAMENTOS]: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al consultar la base de datos"})
		return
	}
	defer rows.Close()

	departamentos := []DepartamentoDTO{}
	for rows.Next() {
		var d DepartamentoDTO
		if err := rows.Scan(&d.ID, &d.Nombre); err == nil {
			departamentos = append(departamentos, d)
		}
	}

	c.JSON(http.StatusOK, departamentos)
}
