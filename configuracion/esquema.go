package configuracion

import (
	"database/sql"
	"log"
)

// VerificarEsquema comprueba que la migración 001 esté aplicada.
//
// El backend depende de aprobaciones_rrhh y de incluye_supervisor para el
// flujo de aprobación. Sin ellas, cada aprobación fallaría con un error de
// PostgreSQL en tiempo de ejecución y el operador tendría que deducir la
// causa desde un 500. Es preferible no arrancar y decir exactamente qué falta.
func VerificarEsquema(db *sql.DB) {
	faltantes := []string{}

	if !existeTabla(db, "aprobaciones_rrhh") {
		faltantes = append(faltantes, "tabla aprobaciones_rrhh")
	}
	if !existeColumna(db, "registros_alimentacion", "incluye_supervisor") {
		faltantes = append(faltantes, "columna registros_alimentacion.incluye_supervisor")
	}

	if len(faltantes) > 0 {
		log.Printf("[ESQUEMA] Falta aplicar la migración 001. No encontrado: %v", faltantes)
		log.Fatal("[ESQUEMA] Ejecute:\n" +
			"  docker exec postgres pg_dump -U postgres -d alimentacion > respaldo.sql\n" +
			"  docker exec -i postgres psql -U postgres -d alimentacion -v ON_ERROR_STOP=1 \\\n" +
			"      < migraciones/001_aprobaciones_y_areas.sql")
	}

	log.Println("[ESQUEMA] Migración 001 verificada.")
}

func existeTabla(db *sql.DB, tabla string) bool {
	var existe bool
	err := db.QueryRow(`
		SELECT EXISTS (
			SELECT 1 FROM information_schema.tables
			WHERE table_schema = 'public' AND table_name = $1
		)`, tabla).Scan(&existe)
	return err == nil && existe
}

func existeColumna(db *sql.DB, tabla, columna string) bool {
	var existe bool
	err := db.QueryRow(`
		SELECT EXISTS (
			SELECT 1 FROM information_schema.columns
			WHERE table_schema = 'public' AND table_name = $1 AND column_name = $2
		)`, tabla, columna).Scan(&existe)
	return err == nil && existe
}
