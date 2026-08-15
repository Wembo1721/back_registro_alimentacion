-- =====================================================================
-- Fiorentina Flowers · Datos iniciales para un entorno nuevo
--
-- Deja la base utilizable: los 5 roles, la empresa, sus áreas y una cuenta de
-- administrador con la que entrar y dar de alta al resto del personal desde la
-- propia aplicación.
--
-- Idempotente: reejecutarlo no duplica nada ni pisa contraseñas existentes.
--
-- Uso (los valores entre comillas son los que hay que cambiar):
--
--   psql "$DATABASE_URL" -v ON_ERROR_STOP=1 \
--        -v empresa_nombre="Fiorentina Flowers S.A." \
--        -v empresa_ruc="1790012345001" \
--        -v admin_nombre="Nombre del Administrador" \
--        -v admin_correo="administrador@fiorentina.com" \
--        -v admin_clave="UnaClaveLargaYUnica" \
--        -f migraciones/010_semilla_inicial.sql
--
-- La contraseña se cifra con bcrypt dentro de PostgreSQL, así que no viaja en
-- claro a ningún archivo de la aplicación. Requiere la extensión pgcrypto; si
-- el proveedor no la permite, ver la alternativa al final del archivo.
-- =====================================================================

\set ON_ERROR_STOP on

-- Valores por defecto para no fallar si se ejecuta sin parámetros.
\if :{?empresa_nombre} \else \set empresa_nombre 'Fiorentina Flowers' \endif
\if :{?empresa_ruc}    \else \set empresa_ruc    '9999999999001'      \endif
\if :{?admin_nombre}   \else \set admin_nombre   'Administrador del Sistema' \endif
\if :{?admin_correo}   \else \set admin_correo   'administrador@fiorentina.com' \endif
\if :{?admin_clave}    \else \set admin_clave    'CambiarEstaClave2026' \endif

CREATE EXTENSION IF NOT EXISTS pgcrypto;

BEGIN;

-- ---------------------------------------------------------------------
-- 1. Roles
--
-- Los códigos son contrato con el backend: aparecen literalmente en
-- middlewares.RequerirRol y en modelos/usuario.go. No renombrarlos.
-- ---------------------------------------------------------------------
INSERT INTO roles (codigo, descripcion) VALUES
    ('SUPERADMIN_SAAS',  'Administrador Global de la Plataforma SaaS'),
    ('ADMINISTRADOR',    'Administrador de la Empresa Cliente'),
    ('RECURSOS_HUMANOS', 'Supervisión y Aprobación de Alimentación'),
    ('SUPERVISOR',       'Registro de Alimentación de Trabajadores'),
    ('CHEF',             'Visualización Consolidada en Cocina')
ON CONFLICT (codigo) DO NOTHING;

-- ---------------------------------------------------------------------
-- 2. Empresa
-- ---------------------------------------------------------------------
INSERT INTO empresas (nombre, ruc)
VALUES (:'empresa_nombre', :'empresa_ruc')
ON CONFLICT (ruc) DO NOTHING;

-- ---------------------------------------------------------------------
-- 3. Áreas
--
-- Ajustar esta lista a las áreas reales antes de dar acceso a los usuarios
-- finales: cada supervisor necesita la suya para poder registrar.
-- ---------------------------------------------------------------------
INSERT INTO departamentos (empresa_id, nombre)
SELECT e.id, a.nombre
FROM empresas e
CROSS JOIN (VALUES
    ('Administración General'),
    ('Cultivo'),
    ('Poscosecha'),
    ('Mantenimiento'),
    ('Logística')
) AS a(nombre)
WHERE e.ruc = :'empresa_ruc'
ON CONFLICT (empresa_id, nombre) DO NOTHING;

-- ---------------------------------------------------------------------
-- 4. Administrador inicial
--
-- Es la única cuenta que se crea por SQL. A partir de aquí, el resto del
-- personal se da de alta desde la aplicación, que aplica las validaciones
-- (área obligatoria para supervisores, sin escalada a SUPERADMIN_SAAS).
--
-- gen_salt('bf', 12) produce un hash $2a$12$… idéntico al que genera
-- golang.org/x/crypto/bcrypt con coste 12, que es el que usa el backend.
-- ---------------------------------------------------------------------
INSERT INTO usuarios (empresa_id, nombre_completo, correo_electronico, contrasena_encriptada, activo)
SELECT e.id, :'admin_nombre', :'admin_correo', crypt(:'admin_clave', gen_salt('bf', 12)), TRUE
FROM empresas e
WHERE e.ruc = :'empresa_ruc'
ON CONFLICT (correo_electronico) DO NOTHING;

INSERT INTO roles_usuarios (usuario_id, rol_id)
SELECT u.id, r.id
FROM usuarios u, roles r
WHERE u.correo_electronico = :'admin_correo' AND r.codigo = 'ADMINISTRADOR'
ON CONFLICT DO NOTHING;

COMMIT;

-- ---------------------------------------------------------------------
-- Verificación
-- ---------------------------------------------------------------------
SELECT
    (SELECT count(*) FROM roles)          AS roles,
    (SELECT count(*) FROM empresas)       AS empresas,
    (SELECT count(*) FROM departamentos)  AS areas,
    (SELECT count(*) FROM usuarios)       AS usuarios;

SELECT u.correo_electronico,
       string_agg(r.codigo, ',') AS roles,
       u.contrasena_encriptada LIKE '$2%' AS clave_cifrada_bcrypt
FROM usuarios u
JOIN roles_usuarios ru ON ru.usuario_id = u.id
JOIN roles r ON r.id = ru.rol_id
GROUP BY 1, 3;

-- =====================================================================
-- SIN pgcrypto
--
-- Si el proveedor no permite la extensión, generar el hash fuera y pegarlo:
--
--   cd backend-alimentacion && go run ./cmd/hashclave "UnaClaveLargaYUnica"
--
-- y sustituir en el paso 4:
--   crypt(:'admin_clave', gen_salt('bf', 12))   ->   '$2a$12$…el hash…'
--
-- CAMBIAR LA CONTRASEÑA tras el primer inicio de sesión: queda en el historial
-- de la terminal y en el archivo de comandos de psql.
-- =====================================================================
