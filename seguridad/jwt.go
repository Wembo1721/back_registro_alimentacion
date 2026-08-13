package seguridad

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// ClaveSecretaJWT la fija main.go desde JWT_SECRET al arrancar.
// El valor inicial solo aplica en desarrollo: en modo release el arranque
// aborta si la variable de entorno no está definida.
var ClaveSecretaJWT = []byte("ClaveSuperSecretaFiorentinaFlowers2026")

// DuracionToken es corta a propósito. Al no existir todavía refresh tokens,
// obliga a reautenticar cada 15 minutos: es la deuda a saldar en el Día 3.
const DuracionToken = 15 * time.Minute

// ClaimsPersonalizados viaja firmado en cada petición.
//
// DepartamentoID es un campo propio: antes el área se transportaba dentro del
// claim "correo", lo que dejaba el correo real inaccesible y el área imposible
// de leer sin ambigüedad. El backend usa este claim como origen de verdad del
// área del supervisor, ignorando lo que envíe el cliente.
type ClaimsPersonalizados struct {
	UsuarioID      string   `json:"usuario_id"`
	EmpresaID      string   `json:"empresa_id"`
	DepartamentoID string   `json:"departamento_id"`
	Correo         string   `json:"correo"`
	Roles          []string `json:"roles"`
	jwt.RegisteredClaims
}

// GenerarTokenJWT firma el token de sesión.
func GenerarTokenJWT(usuarioID, empresaID, departamentoID, correo string, roles []string) (string, error) {
	claims := ClaimsPersonalizados{
		UsuarioID:      usuarioID,
		EmpresaID:      empresaID,
		DepartamentoID: departamentoID,
		Correo:         correo,
		Roles:          roles,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(DuracionToken)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(ClaveSecretaJWT)
}
