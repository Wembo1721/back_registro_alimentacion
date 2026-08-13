package modelos

import "errors"

// Errores de dominio. Los servicios los devuelven y los controladores los
// traducen a códigos HTTP, de forma que la capa de negocio no dependa de HTTP.
var (
	// ErrSinArea: el usuario no tiene departamento_id asignado y por tanto no
	// puede registrar raciones. Se traduce a 409 Conflict, no a un error de
	// clave foránea de PostgreSQL.
	ErrSinArea = errors.New("el usuario no tiene un área asignada")

	// ErrNoEncontrado: el recurso no existe o pertenece a otra empresa.
	// Ambos casos devuelven 404 deliberadamente: distinguirlos permitiría
	// enumerar registros de otros tenants.
	ErrNoEncontrado = errors.New("registro no encontrado en su empresa")

	// ErrEstadoInvalido: la transición solicitada no es válida desde el estado
	// actual (aprobar algo ya aprobado, despachar algo rechazado).
	ErrEstadoInvalido = errors.New("el registro no está en un estado que permita esta operación")

	// ErrPedidoDuplicado: ya existe un pedido para esa área, tipo de comida y
	// fecha (restricción unico_pedido_depto_tipo_fecha).
	ErrPedidoDuplicado = errors.New("ya existe un pedido para esta área y tipo de comida hoy")

	// ErrAreaInvalida: el departamento indicado no existe o es de otra empresa.
	ErrAreaInvalida = errors.New("el área indicada no existe en su empresa")

	// --- Gestión de usuarios ---

	// ErrUltimoAdministrador: la operación dejaría la empresa sin ningún
	// administrador activo y nadie podría volver a gestionar el sistema.
	ErrUltimoAdministrador = errors.New("no puede quedarse sin administradores: delegue primero la administración a otra persona")

	// ErrOperacionSobreSiMismo: eliminar o desactivar la propia cuenta deja al
	// administrador fuera del sistema de forma irreversible desde la interfaz.
	// Ceder la administración se hace con "delegar y renunciar", que obliga a
	// nombrar sucesor.
	ErrOperacionSobreSiMismo = errors.New("no puede aplicar esta operación sobre su propia cuenta")

	// ErrUsuarioConHistorial: el usuario ya registró, aprobó o despachó
	// raciones. Borrarlo destruiría la trazabilidad; se desactiva.
	ErrUsuarioConHistorial = errors.New("el usuario tiene historial registrado: desactívelo en lugar de eliminarlo")

	// ErrRolInexistente: el código de rol no está en la tabla roles.
	ErrRolInexistente = errors.New("el rol especificado no existe")

	// ErrEscaladaPrivilegios: un ADMINISTRADOR no puede crear ni asignar
	// SUPERADMIN_SAAS, que es el administrador global de la plataforma.
	ErrEscaladaPrivilegios = errors.New("no puede asignar el rol SUPERADMIN_SAAS")

	// ErrSupervisorSinArea: un supervisor sin área no puede registrar nada.
	ErrSupervisorSinArea = errors.New("un supervisor necesita un área asignada")

	// ErrCorreoDuplicado: el correo ya pertenece a otro usuario.
	ErrCorreoDuplicado = errors.New("el correo electrónico ya está registrado")

	// ErrUsuarioInactivo: no se delega la administración a una cuenta inactiva.
	ErrUsuarioInactivo = errors.New("el usuario está inactivo: actívelo antes de delegarle la administración")
)
