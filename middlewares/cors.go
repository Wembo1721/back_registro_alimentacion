package middlewares

import (
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// CORS habilita el consumo de la API desde la build Web de Flutter.
//
// Sin estas cabeceras el navegador bloquea toda petición del portal web:
// la app móvil funciona igual porque no aplica la política de mismo origen,
// así que el fallo solo aparece en el target Web.
//
// No se usan cookies ni credenciales —la sesión viaja en el encabezado
// Authorization—, por lo que no se emite Access-Control-Allow-Credentials y
// el comodín "*" es admisible.
//
// Configuración: CORS_ORIGENES="https://portal.fiorentina.com,https://otro.com"
// El valor "*" permite cualquier origen y es el predeterminado en desarrollo.
func CORS(origenes []string) gin.HandlerFunc {
	permitidos := make(map[string]bool, len(origenes))
	comodin := false

	for _, o := range origenes {
		o = strings.TrimSpace(o)
		if o == "" {
			continue
		}
		if o == "*" {
			comodin = true
		}
		permitidos[o] = true
	}

	if comodin {
		log.Println("[CORS] cualquier origen permitido. Defina CORS_ORIGENES en producción.")
	}

	return func(c *gin.Context) {
		origen := c.GetHeader("Origin")

		if origen != "" && (comodin || permitidos[origen]) {
			valor := origen
			if comodin {
				valor = "*"
			}
			c.Header("Access-Control-Allow-Origin", valor)
			c.Header("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, DELETE, OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization")
			c.Header("Access-Control-Max-Age", "86400")
			if !comodin {
				// Distintos orígenes reciben distinta respuesta: sin esto una
				// caché intermedia podría servirle a un origen la cabecera de otro.
				c.Header("Vary", "Origin")
			}
		}

		// El navegador envía OPTIONS antes de cualquier petición con
		// Authorization; debe responderse sin pasar por la autenticación.
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
