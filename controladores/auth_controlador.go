package controladores

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"log"
	"net/http"
	"time"

	"backend-alimentacion/modelos"
	"backend-alimentacion/seguridad"
	"backend-alimentacion/servicios"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type AuthControlador struct {
	DB       *sql.DB
	Usuarios *servicios.UsuarioServicio
}

type LoginDTO struct {
	CorreoElectronico string `json:"correo_electronico" binding:"required"`
	Contrasena        string `json:"contrasena" binding:"required"`
}

func (ac *AuthControlador) Login(c *gin.Context) {
	var dto LoginDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos de entrada inválidos"})
		return
	}

	var usuarioID, empresaID, deptoID, dbPassword string

	// contrasena_encriptada es NULL en cuentas creadas solo con Google Auth:
	// COALESCE evita el error de escaneo y deja que bcrypt falle limpiamente.
	query := `
		SELECT
			u.id::text,
			u.empresa_id::text,
			COALESCE(u.departamento_id::text, '') AS departamento_id,
			COALESCE(u.contrasena_encriptada, '')  AS contrasena
		FROM usuarios u
		WHERE u.correo_electronico = $1 AND u.activo = TRUE`

	err := ac.DB.QueryRow(query, dto.CorreoElectronico).Scan(
		&usuarioID,
		&empresaID,
		&deptoID,
		&dbPassword,
	)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Credenciales inválidas o usuario inactivo"})
		return
	}

	// Verificar contraseña bcrypt
	if !seguridad.ComprobarPassword(dto.Contrasena, dbPassword) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Credenciales inválidas"})
		return
	}

	// Todos los roles, no solo el primero: un usuario puede ser a la vez
	// SUPERVISOR y RECURSOS_HUMANOS y necesita los permisos de ambos.
	roles := ac.obtenerRolesUsuario(usuarioID)
	if len(roles) == 0 {
		log.Printf("[LOGIN] usuario %s sin roles en roles_usuarios", dto.CorreoElectronico)
	}

	token, err := seguridad.GenerarTokenJWT(usuarioID, empresaID, deptoID, dto.CorreoElectronico, roles)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al generar token de acceso"})
		return
	}

	rolPrincipal := ""
	if len(roles) > 0 {
		rolPrincipal = roles[0]
	}

	c.JSON(http.StatusOK, gin.H{
		"token": token,
		"rol":   rolPrincipal, // compatibilidad con clientes existentes
		"roles": roles,
	})
}

func (ac *AuthControlador) SolicitarReset(c *gin.Context) {
	var req struct {
		Correo string `json:"correo_electronico" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Correo requerido"})
		return
	}

	var usuarioID string
	if err := ac.DB.QueryRow(`SELECT id FROM usuarios WHERE correo_electronico = $1 AND activo = TRUE`, req.Correo).Scan(&usuarioID); err != nil {
		c.JSON(http.StatusOK, gin.H{"mensaje": "Si el correo existe, se procesará la solicitud"})
		return
	}

	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al procesar solicitud"})
		return
	}
	tokenReset := hex.EncodeToString(bytes)

	_, err := ac.DB.Exec(`INSERT INTO restablecimientos_contrasena (usuario_id, token, expira_en) VALUES ($1, $2, $3)`,
		usuarioID, tokenReset, time.Now().Add(15*time.Minute))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al procesar solicitud"})
		return
	}

	// PENDIENTE (Día 2): enviar el token por correo con net/smtp.
	// Hasta entonces se registra en el log del servidor, al que solo tiene
	// acceso el operador. Devolverlo en la respuesta HTTP —como se hacía
	// antes con "token_debug"— permitía a cualquiera restablecer la clave de
	// cualquier correo válido.
	log.Printf("[RESET] token generado para %s: %s (expira en 15 min)", req.Correo, tokenReset)

	c.JSON(http.StatusOK, gin.H{
		"mensaje": "Si el correo existe, se enviarán las instrucciones de restablecimiento",
	})
}

func (ac *AuthControlador) ConfirmarReset(c *gin.Context) {
	var req struct {
		Token           string `json:"token" binding:"required"`
		NuevaContrasena string `json:"nueva_contrasena" binding:"required,min=6"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Token y nueva contraseña válida requeridos"})
		return
	}

	var usuarioID string
	var expiraEn time.Time
	var usado bool

	err := ac.DB.QueryRow(`SELECT usuario_id, expira_en, usado FROM restablecimientos_contrasena WHERE token = $1`, req.Token).
		Scan(&usuarioID, &expiraEn, &usado)

	if err != nil || usado || time.Now().After(expiraEn) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Token inválido o expirado"})
		return
	}

	hashClave, err := bcrypt.GenerateFromPassword([]byte(req.NuevaContrasena), 12)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al encriptar contraseña"})
		return
	}

	tx, err := ac.DB.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error de base de datos"})
		return
	}
	defer tx.Rollback()

	tx.Exec(`UPDATE usuarios SET contrasena_encriptada = $1 WHERE id = $2`, string(hashClave), usuarioID)
	tx.Exec(`UPDATE restablecimientos_contrasena SET usado = TRUE WHERE token = $1`, req.Token)

	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al guardar cambios"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"mensaje": "Contraseña actualizada exitosamente"})
}

func (ac *AuthControlador) obtenerRolesUsuario(usuarioID string) []string {
	rows, err := ac.DB.Query(`
		SELECT r.codigo 
		FROM roles r 
		JOIN roles_usuarios ru ON r.id = ru.rol_id 
		WHERE ru.usuario_id = $1`, usuarioID)
	if err != nil {
		return []string{}
	}
	defer rows.Close()

	roles := []string{}
	for rows.Next() {
		var r string
		if err := rows.Scan(&r); err == nil {
			roles = append(roles, r)
		}
	}
	return roles
}

type RegistroDTO struct {
	NombreCompleto    string `json:"nombre_completo" binding:"required"`
	CorreoElectronico string `json:"correo_electronico" binding:"required,email"`
	Contrasena        string `json:"contrasena" binding:"required,min=8"`
	Rol               string `json:"rol" binding:"required"`
	// Obligatorio para SUPERVISOR: sin área no puede registrar raciones.
	DepartamentoID string `json:"departamento_id"`
}

// RegistrarUsuario da de alta un usuario. Requiere token de ADMINISTRADOR.
//
// Delega en UsuarioServicio para que el alta aplique exactamente las mismas
// reglas que POST /usuarios: dos caminos con validaciones distintas acaban
// divergiendo, y uno de ellos se convierte en el hueco por donde entra un
// usuario mal formado.
func (ac *AuthControlador) RegistrarUsuario(c *gin.Context) {
	var dto RegistroDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos: " + err.Error()})
		return
	}

	usuarioID, err := ac.Usuarios.Crear(sesionDe(c), modelos.NuevoUsuario{
		NombreCompleto:    dto.NombreCompleto,
		CorreoElectronico: dto.CorreoElectronico,
		Contrasena:        dto.Contrasena,
		Roles:             []string{dto.Rol},
		DepartamentoID:    dto.DepartamentoID,
	}, c.ClientIP())

	if err != nil {
		responderError(c, "REGISTRAR_USUARIO", err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"mensaje":    "Usuario registrado exitosamente",
		"usuario_id": usuarioID,
	})
}
