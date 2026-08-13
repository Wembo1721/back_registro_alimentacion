package configuracion

import (
	"bufio"
	"log"
	"os"
	"strings"
)

// CargarArchivoEnv lee un archivo .env y exporta sus claves al entorno.
//
// Implementación propia en lugar de una dependencia externa: el formato que
// usa el proyecto es CLAVE=valor sin comillas ni interpolación, y así el
// backend no suma dependencias por 30 líneas de código.
//
// Las variables ya presentes en el entorno tienen prioridad: en producción
// mandan las del contenedor, no un .env olvidado en la imagen.
func CargarArchivoEnv(ruta string) {
	archivo, err := os.Open(ruta)
	if err != nil {
		log.Printf("[CONFIG] sin archivo %s, se usan las variables del entorno", ruta)
		return
	}
	defer archivo.Close()

	escaner := bufio.NewScanner(archivo)
	cargadas := 0
	for escaner.Scan() {
		linea := strings.TrimSpace(escaner.Text())
		if linea == "" || strings.HasPrefix(linea, "#") {
			continue
		}

		clave, valor, encontrado := strings.Cut(linea, "=")
		if !encontrado {
			continue
		}

		clave = strings.TrimSpace(clave)
		valor = strings.Trim(strings.TrimSpace(valor), `"'`)

		if _, yaExiste := os.LookupEnv(clave); yaExiste {
			continue
		}
		if err := os.Setenv(clave, valor); err == nil {
			cargadas++
		}
	}

	log.Printf("[CONFIG] %d variables cargadas desde %s", cargadas, ruta)
}

// ObtenerEnv devuelve la variable o el valor por defecto indicado.
func ObtenerEnv(clave, valorPorDefecto string) string {
	if valor, existe := os.LookupEnv(clave); existe && valor != "" {
		return valor
	}
	return valorPorDefecto
}

// RequerirEnv obtiene una variable sensible.
//
// En modo release aborta el arranque si falta, en lugar de continuar con un
// valor por defecto conocido y embebido en el binario: un JWT_SECRET
// predeterminado permite a cualquiera firmar tokens válidos.
func RequerirEnv(clave, valorDesarrollo string, esProduccion bool) string {
	valor, existe := os.LookupEnv(clave)
	if existe && valor != "" {
		return valor
	}

	if esProduccion {
		log.Fatalf("[CONFIG] %s es obligatoria en modo release. Defínala antes de arrancar.", clave)
	}

	log.Printf("[CONFIG] ADVERTENCIA: %s no definida, se usa el valor de desarrollo", clave)
	return valorDesarrollo
}
