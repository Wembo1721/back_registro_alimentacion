package repositorios

import (
	"database/sql"
	"errors"

	"backend-alimentacion/modelos"

	"github.com/lib/pq"
)

type UsuarioRepositorio struct {
	db *sql.DB
}

func NuevoUsuarioRepositorio(db *sql.DB) *UsuarioRepositorio {
	return &UsuarioRepositorio{db: db}
}

// Listar devuelve los usuarios de la empresa con sus roles y si son
// eliminables.
//
// PuedeEliminarse se calcula aquí y no en la interfaz porque depende de tres
// tablas: la app no debería tener que consultarlas para decidir qué botón
// mostrar.
func (r *UsuarioRepositorio) Listar(empresaID string) ([]modelos.Usuario, error) {
	const consulta = `
		SELECT u.id::text,
		       u.nombre_completo,
		       u.correo_electronico,
		       COALESCE(u.departamento_id::text, '') AS departamento_id,
		       COALESCE(d.nombre, '')                AS departamento,
		       COALESCE(ARRAY_AGG(r.codigo) FILTER (WHERE r.codigo IS NOT NULL), '{}') AS roles,
		       u.activo,
		       NOT EXISTS (SELECT 1 FROM registros_alimentacion ra WHERE ra.usuario_supervisor_id = u.id)
		         AND NOT EXISTS (SELECT 1 FROM despachos_alimentacion de WHERE de.usuario_chef_id = u.id)
		         AND NOT EXISTS (SELECT 1 FROM aprobaciones_rrhh ap WHERE ap.usuario_rrhh_id = u.id) AS puede_eliminarse
		FROM usuarios u
		LEFT JOIN departamentos  d  ON d.id  = u.departamento_id
		LEFT JOIN roles_usuarios ru ON ru.usuario_id = u.id
		LEFT JOIN roles          r  ON r.id  = ru.rol_id
		WHERE u.empresa_id = $1
		GROUP BY u.id, d.nombre
		ORDER BY u.activo DESC, u.nombre_completo`

	filas, err := r.db.Query(consulta, empresaID)
	if err != nil {
		return nil, err
	}
	defer filas.Close()

	usuarios := []modelos.Usuario{}
	for filas.Next() {
		var u modelos.Usuario
		if err := filas.Scan(&u.ID, &u.NombreCompleto, &u.CorreoElectronico,
			&u.DepartamentoID, &u.Departamento, pq.Array(&u.Roles),
			&u.Activo, &u.PuedeEliminarse); err != nil {
			return nil, err
		}
		usuarios = append(usuarios, u)
	}
	return usuarios, filas.Err()
}

// Obtener trae un usuario de la empresa indicada. Devuelve ErrNoEncontrado si
// no existe o pertenece a otro tenant: son indistinguibles a propósito.
func (r *UsuarioRepositorio) Obtener(empresaID, usuarioID string) (modelos.Usuario, error) {
	const consulta = `
		SELECT u.id::text, u.nombre_completo, u.correo_electronico,
		       COALESCE(u.departamento_id::text, ''), COALESCE(d.nombre, ''),
		       COALESCE(ARRAY_AGG(r.codigo) FILTER (WHERE r.codigo IS NOT NULL), '{}'),
		       u.activo
		FROM usuarios u
		LEFT JOIN departamentos  d  ON d.id  = u.departamento_id
		LEFT JOIN roles_usuarios ru ON ru.usuario_id = u.id
		LEFT JOIN roles          r  ON r.id  = ru.rol_id
		WHERE u.id = $1 AND u.empresa_id = $2
		GROUP BY u.id, d.nombre`

	var u modelos.Usuario
	err := r.db.QueryRow(consulta, usuarioID, empresaID).Scan(
		&u.ID, &u.NombreCompleto, &u.CorreoElectronico,
		&u.DepartamentoID, &u.Departamento, pq.Array(&u.Roles), &u.Activo)

	if errors.Is(err, sql.ErrNoRows) {
		return u, modelos.ErrNoEncontrado
	}
	return u, err
}

// ContarAdministradoresActivos cuenta los administradores activos de la
// empresa, opcionalmente excluyendo a uno.
//
// Es la consulta que impide dejar el sistema sin nadie que pueda gestionarlo.
func (r *UsuarioRepositorio) ContarAdministradoresActivos(empresaID, excluirID string) (int, error) {
	const consulta = `
		SELECT COUNT(DISTINCT u.id)
		FROM usuarios u
		JOIN roles_usuarios ru ON ru.usuario_id = u.id
		JOIN roles r ON r.id = ru.rol_id
		WHERE u.empresa_id = $1
		  AND u.activo = TRUE
		  AND r.codigo IN ('ADMINISTRADOR', 'SUPERADMIN_SAAS')
		  AND ($2 = '' OR u.id::text <> $2)`

	var total int
	err := r.db.QueryRow(consulta, empresaID, excluirID).Scan(&total)
	return total, err
}

// TieneHistorial indica si el usuario dejó rastro en el flujo operativo.
func (r *UsuarioRepositorio) TieneHistorial(usuarioID string) (bool, error) {
	const consulta = `
		SELECT EXISTS (SELECT 1 FROM registros_alimentacion WHERE usuario_supervisor_id = $1)
		    OR EXISTS (SELECT 1 FROM despachos_alimentacion  WHERE usuario_chef_id       = $1)
		    OR EXISTS (SELECT 1 FROM aprobaciones_rrhh       WHERE usuario_rrhh_id       = $1)`

	var tiene bool
	err := r.db.QueryRow(consulta, usuarioID).Scan(&tiene)
	return tiene, err
}

func (r *UsuarioRepositorio) RolExiste(codigo string) (bool, error) {
	var existe bool
	err := r.db.QueryRow(`SELECT EXISTS (SELECT 1 FROM roles WHERE codigo = $1)`, codigo).Scan(&existe)
	return existe, err
}

func (r *UsuarioRepositorio) AreaPerteneceAEmpresa(empresaID, departamentoID string) (bool, error) {
	var existe bool
	err := r.db.QueryRow(
		`SELECT EXISTS (SELECT 1 FROM departamentos WHERE id = $1 AND empresa_id = $2)`,
		departamentoID, empresaID).Scan(&existe)
	return existe, err
}

// Crear da de alta el usuario y le asigna sus roles en una transacción.
func (r *UsuarioRepositorio) Crear(empresaID string, dto modelos.NuevoUsuario, hashClave string) (string, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback() //nolint:errcheck // no-op tras un Commit exitoso

	var usuarioID string
	err = tx.QueryRow(`
		INSERT INTO usuarios (empresa_id, nombre_completo, correo_electronico,
		                      contrasena_encriptada, departamento_id, activo)
		VALUES ($1, $2, $3, $4, NULLIF($5, '')::uuid, TRUE)
		RETURNING id::text`,
		empresaID, dto.NombreCompleto, dto.CorreoElectronico, hashClave, dto.DepartamentoID).Scan(&usuarioID)

	var pgErr *pq.Error
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return "", modelos.ErrCorreoDuplicado
	}
	if err != nil {
		return "", err
	}

	if err := asignarRoles(tx, usuarioID, dto.Roles); err != nil {
		return "", err
	}

	return usuarioID, tx.Commit()
}

// ReemplazarRol deja al usuario con un único rol.
//
// El sistema asigna un rol por persona; sustituir en vez de acumular evita
// que alguien conserve permisos de un cargo anterior tras un cambio de puesto.
func (r *UsuarioRepositorio) ReemplazarRol(empresaID, usuarioID, rol string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck

	if err := verificarPertenencia(tx, empresaID, usuarioID); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM roles_usuarios WHERE usuario_id = $1`, usuarioID); err != nil {
		return err
	}
	if err := asignarRoles(tx, usuarioID, []string{rol}); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *UsuarioRepositorio) CambiarArea(empresaID, usuarioID, departamentoID string) error {
	res, err := r.db.Exec(
		`UPDATE usuarios SET departamento_id = NULLIF($1, '')::uuid WHERE id = $2 AND empresa_id = $3`,
		departamentoID, usuarioID, empresaID)
	return filaAfectada(res, err)
}

func (r *UsuarioRepositorio) CambiarEstado(empresaID, usuarioID string, activo bool) error {
	res, err := r.db.Exec(
		`UPDATE usuarios SET activo = $1 WHERE id = $2 AND empresa_id = $3`,
		activo, usuarioID, empresaID)
	return filaAfectada(res, err)
}

// Eliminar borra al usuario definitivamente.
//
// roles_usuarios y restablecimientos_contrasena caen en cascada; auditoria
// conserva el evento con usuario_id en NULL. Si quedara historial operativo,
// PostgreSQL rechaza el borrado: el servicio lo comprueba antes para devolver
// un mensaje entendible en vez de un error de clave foránea.
func (r *UsuarioRepositorio) Eliminar(empresaID, usuarioID string) error {
	res, err := r.db.Exec(`DELETE FROM usuarios WHERE id = $1 AND empresa_id = $2`, usuarioID, empresaID)

	var pgErr *pq.Error
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return modelos.ErrUsuarioConHistorial
	}
	return filaAfectada(res, err)
}

// Delegar concede la administración al destinatario y, si el actual renuncia,
// lo degrada en la misma transacción.
//
// Atómico a propósito: un fallo entre ambos pasos dejaría la empresa con dos
// administradores o con ninguno.
func (r *UsuarioRepositorio) Delegar(empresaID, destinoID, actualID, rolSaliente string, renunciar bool) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck

	if err := verificarPertenencia(tx, empresaID, destinoID); err != nil {
		return err
	}

	if _, err := tx.Exec(`DELETE FROM roles_usuarios WHERE usuario_id = $1`, destinoID); err != nil {
		return err
	}
	if err := asignarRoles(tx, destinoID, []string{modelos.RolAdmin}); err != nil {
		return err
	}

	if renunciar {
		if _, err := tx.Exec(`DELETE FROM roles_usuarios WHERE usuario_id = $1`, actualID); err != nil {
			return err
		}
		if err := asignarRoles(tx, actualID, []string{rolSaliente}); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// --- auxiliares ---

func asignarRoles(tx *sql.Tx, usuarioID string, roles []string) error {
	for _, codigo := range roles {
		res, err := tx.Exec(`
			INSERT INTO roles_usuarios (usuario_id, rol_id)
			SELECT $1, id FROM roles WHERE codigo = $2
			ON CONFLICT DO NOTHING`, usuarioID, codigo)
		if err != nil {
			return err
		}
		// Cero filas significa que el código de rol no existe: el SELECT no
		// devolvió nada y el INSERT no insertó.
		if filas, _ := res.RowsAffected(); filas == 0 {
			return modelos.ErrRolInexistente
		}
	}
	return nil
}

func verificarPertenencia(tx *sql.Tx, empresaID, usuarioID string) error {
	var existe bool
	if err := tx.QueryRow(
		`SELECT EXISTS (SELECT 1 FROM usuarios WHERE id = $1 AND empresa_id = $2)`,
		usuarioID, empresaID).Scan(&existe); err != nil {
		return err
	}
	if !existe {
		return modelos.ErrNoEncontrado
	}
	return nil
}

func filaAfectada(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	filas, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if filas == 0 {
		return modelos.ErrNoEncontrado
	}
	return nil
}
