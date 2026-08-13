package middlewares

import (
	"net/http"
	"strings"

	"backend-alimentacion/seguridad"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// AutenticarJWT valida la firma de la petición e inyecta los datos de sesión
// en el contexto.
//
// Los valores que deja aquí son la ÚNICA fuente de identidad para las capas
// superiores: ningún controlador debe leer empresa_id, usuario_id ni
// departamento_id del cuerpo o del query string de la petición.
func AutenticarJWT() gin.HandlerFunc {
	return func(c *gin.Context) {
		headerAuth := c.GetHeader("Authorization")
		if headerAuth == "" || !strings.HasPrefix(headerAuth, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Token de autorización requerido"})
			return
		}

		tokenStr := strings.TrimPrefix(headerAuth, "Bearer ")
		claims := &seguridad.ClaimsPersonalizados{}

		token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
			return seguridad.ClaveSecretaJWT, nil
		}, jwt.WithValidMethods([]string{"HS256"}))

		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Token inválido o expirado"})
			return
		}

		// Inyección de contexto: garantiza el aislamiento multi-tenant.
		c.Set("usuario_id", claims.UsuarioID)
		c.Set("empresa_id", claims.EmpresaID)
		c.Set("departamento_id", claims.DepartamentoID)
		c.Set("correo", claims.Correo)
		c.Set("roles", claims.Roles)

		c.Next()
	}
}

// RequerirRol restringe el acceso según una lista de códigos de roles permitidos.
func RequerirRol(rolesPermitidos ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		valor, existe := c.Get("roles")
		if !existe {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Acceso denegado: sin roles asignados"})
			return
		}

		rolesUsuario, ok := valor.([]string)
		if !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Acceso denegado: roles ilegibles"})
			return
		}

		for _, rolRequerido := range rolesPermitidos {
			for _, rol := range rolesUsuario {
				if rol == rolRequerido {
					c.Next()
					return
				}
			}
		}

		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "No posee permisos suficientes para esta operación"})
	}
}
