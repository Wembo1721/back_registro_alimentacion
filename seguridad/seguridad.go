package seguridad

import "golang.org/x/crypto/bcrypt"

// ComprobarPassword verifica si la contraseña en texto plano coincide con el hash encriptado
func ComprobarPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// EncriptarPassword (utilidad adicional si necesitas hashear antes de guardar)
func EncriptarPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}
