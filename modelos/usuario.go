package modelos

// Roles reconocidos por el sistema. Deben coincidir con roles.codigo.
const (
	RolSuperadmin = "SUPERADMIN_SAAS"
	RolAdmin      = "ADMINISTRADOR"
	RolRRHH       = "RECURSOS_HUMANOS"
	RolSupervisor = "SUPERVISOR"
	RolChef       = "CHEF"
)

// Usuario es una fila de la pantalla de gestión.
type Usuario struct {
	ID                string   `json:"id"`
	NombreCompleto    string   `json:"nombre_completo"`
	CorreoElectronico string   `json:"correo_electronico"`
	DepartamentoID    string   `json:"departamento_id"`
	Departamento      string   `json:"departamento"`
	Roles             []string `json:"roles"`
	Activo            bool     `json:"activo"`

	// PuedeEliminarse es falso cuando el usuario ya registró, aprobó o
	// despachó algo: borrarlo destruiría esa trazabilidad y además lo impiden
	// las claves foráneas. La interfaz lo usa para ofrecer "Desactivar" en
	// lugar de "Eliminar" sin necesidad de provocar el error primero.
	PuedeEliminarse bool `json:"puede_eliminarse"`
}

// NuevoUsuario es el alta de personal. Lo comparten POST /usuarios y
// POST /auth/registro, que solo se diferencian en la forma del rol.
type NuevoUsuario struct {
	NombreCompleto    string   `json:"nombre_completo" binding:"required"`
	CorreoElectronico string   `json:"correo_electronico" binding:"required,email"`
	Contrasena        string   `json:"contrasena" binding:"required,min=8"`
	Roles             []string `json:"roles" binding:"required,min=1"`
	DepartamentoID    string   `json:"departamento_id"`
}

// CambioUsuario modifica rol y/o área. Los punteros distinguen "no enviado"
// de "enviado vacío": enviar departamento_id vacío desasigna el área.
type CambioUsuario struct {
	Rol            *string `json:"rol"`
	DepartamentoID *string `json:"departamento_id"`
}

// CambioEstadoUsuario activa o desactiva la cuenta.
type CambioEstadoUsuario struct {
	Activo *bool `json:"activo" binding:"required"`
}

// Delegacion traspasa la administración.
//
// Con Renunciar en falso simplemente concede el rol y conviven varios
// administradores. Con Renunciar en verdadero el administrador actual pierde
// el rol en la misma transacción y pasa a RolSaliente.
type Delegacion struct {
	Renunciar   bool   `json:"renunciar"`
	RolSaliente string `json:"rol_saliente"`
}
