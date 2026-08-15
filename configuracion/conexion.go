// Package configuracion resuelve el entorno, la conexión a PostgreSQL y la
// verificación del esquema antes de que arranque el servidor HTTP.
package configuracion

import (
	"database/sql"
	"fmt"
	"log"
	"net/url"
	"time"

	_ "github.com/lib/pq"
)

// InicializarBaseDatos abre y valida la conexión a PostgreSQL.
func InicializarBaseDatos(esProduccion bool) *sql.DB {
	host := ObtenerEnv("DB_HOST", "localhost")
	port := ObtenerEnv("DB_PORT", "5432")
	user := ObtenerEnv("DB_USER", "postgres")
	password := RequerirEnv("DB_PASSWORD", "quickly", esProduccion)
	dbname := ObtenerEnv("DB_NAME", "alimentacion")
	sslmode := ObtenerEnv("DB_SSLMODE", "disable")

	// El corte diario del sistema es CURRENT_DATE, evaluado en la zona horaria
	// de la SESIÓN de PostgreSQL. El servidor de base de datos corre en UTC:
	// sin fijar la zona aquí, todo registro hecho después de las 19:00 en
	// Ecuador se guardaría con la fecha del día siguiente y desaparecería del
	// consolidado de cocina de esa jornada.
	zonaHoraria := ObtenerEnv("DB_TIMEZONE", "America/Guayaquil")

	connStr := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s&timezone=%s",
		user, url.QueryEscape(password), host, port, dbname, sslmode, url.QueryEscape(zonaHoraria))

	// Certificado de la autoridad del proveedor gestionado. Con sslmode=require
	// el tráfico va cifrado pero no se comprueba a quién pertenece el
	// certificado; verify-full lo comprueba y necesita este archivo. Aiven lo
	// entrega en su consola como "CA Certificate".
	if certCA := ObtenerEnv("DB_SSLROOTCERT", ""); certCA != "" {
		connStr += "&sslrootcert=" + url.QueryEscape(certCA)
	}

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("Error configurando la base de datos: %v", err)
	}

	// Límites del pool: el tablero de cocina refresca cada 20 s por chef
	// conectado, así que la API recibe ráfagas periódicas de lecturas cortas.
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err = db.Ping(); err != nil {
		log.Fatalf("No se pudo conectar a PostgreSQL en %s:%s/%s: %v", host, port, dbname, err)
	}

	log.Printf("Conexión a PostgreSQL establecida (%s:%s/%s).", host, port, dbname)
	return db
}
