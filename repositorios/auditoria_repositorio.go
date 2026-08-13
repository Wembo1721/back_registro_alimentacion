package repositorios

import (
	"database/sql"
	"encoding/json"
	"log"
)

// AuditoriaRepositorio escribe la bitácora de acciones críticas.
type AuditoriaRepositorio struct {
	db *sql.DB
}

func NuevoAuditoriaRepositorio(db *sql.DB) *AuditoriaRepositorio {
	return &AuditoriaRepositorio{db: db}
}

// Registrar guarda un evento en segundo plano.
//
// Deliberadamente asíncrono y silencioso ante fallos: la auditoría no debe
// hacer fallar la operación de negocio que la origina. Si la escritura falla,
// queda en el log del servidor.
func (r *AuditoriaRepositorio) Registrar(empresaID, usuarioID, accion, modulo string, detalles map[string]interface{}, ip string) {
	go func() {
		jsonDetalles, err := json.Marshal(detalles)
		if err != nil {
			jsonDetalles = []byte("{}")
		}

		const consulta = `
			INSERT INTO auditoria_eventos (empresa_id, usuario_id, accion, modulo, detalles, direccion_ip)
			VALUES ($1, NULLIF($2, '')::uuid, $3, $4, $5, $6)`

		if _, err := r.db.Exec(consulta, empresaID, usuarioID, accion, modulo, string(jsonDetalles), ip); err != nil {
			log.Printf("[AUDITORIA] no se pudo registrar %s/%s: %v", modulo, accion, err)
		}
	}()
}
