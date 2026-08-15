-- =====================================================================
-- Fiorentina Flowers · Sistema de Alimentación
-- Esquema completo para una base NUEVA (Aiven, QA, equipo de desarrollo)
--
-- Incluye ya todo lo que aporta la migración 001, así que sobre una base
-- vacía este archivo es lo único que hace falta. Ejecutar la 001 después es
-- inofensivo: es idempotente y no encontrará nada que añadir.
--
-- PostgreSQL 13 o superior. Idempotente: puede reejecutarse sin daño.
--
-- Uso:
--   psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f migraciones/000_esquema_completo.sql
--
-- Después, los datos iniciales:
--   psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f migraciones/010_semilla_inicial.sql
-- =====================================================================

-- Sin CREATE EXTENSION a propósito.
--
-- El esquema local usa uuid_generate_v4() de uuid-ossp. Aquí se usa
-- gen_random_uuid(), que está en el núcleo de PostgreSQL desde la versión 13 y
-- genera exactamente el mismo tipo de UUID (v4). Así el script funciona en
-- cualquier proveedor gestionado sin depender de que la extensión esté
-- permitida ni de tener privilegios para crearla.

DO $$
BEGIN
    IF current_setting('server_version_num')::int < 130000 THEN
        RAISE EXCEPTION 'Se requiere PostgreSQL 13 o superior (gen_random_uuid). Versión actual: %',
            current_setting('server_version');
    END IF;
END $$;

BEGIN;

-- ---------------------------------------------------------------------
-- 1. Multi-tenant
-- ---------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS empresas (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nombre     VARCHAR(150) NOT NULL,
    ruc        VARCHAR(20)  NOT NULL UNIQUE,
    activo     BOOLEAN      DEFAULT TRUE,
    creado_en  TIMESTAMPTZ  DEFAULT CURRENT_TIMESTAMP
);

-- Áreas de la empresa. Nombre físico "departamentos"; la interfaz las rotula
-- como "Áreas" y la vista del final concilia ambos vocabularios.
CREATE TABLE IF NOT EXISTS departamentos (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    empresa_id  UUID NOT NULL REFERENCES empresas(id) ON DELETE CASCADE,
    nombre      VARCHAR(120) NOT NULL,
    activo      BOOLEAN     DEFAULT TRUE,
    creado_en   TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT unico_depto_por_empresa UNIQUE (empresa_id, nombre)
);

-- ---------------------------------------------------------------------
-- 2. Identidad y control de acceso
-- ---------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS usuarios (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    empresa_id            UUID NOT NULL REFERENCES empresas(id) ON DELETE CASCADE,
    departamento_id       UUID REFERENCES departamentos(id),
    nombre_completo       VARCHAR(150) NOT NULL,
    correo_electronico    VARCHAR(150) NOT NULL UNIQUE,
    contrasena_encriptada VARCHAR(255),          -- bcrypt; NULL si la cuenta es solo de Google
    google_id             VARCHAR(255) UNIQUE,   -- autenticación híbrida
    activo                BOOLEAN     DEFAULT TRUE,
    creado_en             TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- La columna usuarios.rol del entorno local NO se reproduce aquí: era una
-- segunda fuente de verdad frente a roles_usuarios y ya estaba desincronizada.
-- Ningún archivo .go la lee.

CREATE TABLE IF NOT EXISTS roles (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    codigo      VARCHAR(40) NOT NULL UNIQUE,
    descripcion VARCHAR(160)
);

CREATE TABLE IF NOT EXISTS roles_usuarios (
    usuario_id UUID NOT NULL REFERENCES usuarios(id) ON DELETE CASCADE,
    rol_id     UUID NOT NULL REFERENCES roles(id)    ON DELETE CASCADE,
    PRIMARY KEY (usuario_id, rol_id)
);

-- ---------------------------------------------------------------------
-- 3. Núcleo del negocio
-- ---------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS registros_alimentacion (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    empresa_id            UUID NOT NULL REFERENCES empresas(id) ON DELETE CASCADE,
    departamento_id       UUID NOT NULL REFERENCES departamentos(id),
    usuario_supervisor_id UUID NOT NULL REFERENCES usuarios(id),
    fecha                 DATE NOT NULL DEFAULT CURRENT_DATE,
    tipo_comida           VARCHAR(20) NOT NULL
        CHECK (tipo_comida IN ('DESAYUNO','ALMUERZO','MERIENDA')),
    cantidad_raciones     INTEGER NOT NULL CHECK (cantidad_raciones > 0),
    estado                VARCHAR(20) NOT NULL DEFAULT 'PENDIENTE'
        CHECK (estado IN ('PENDIENTE','APROBADO','RECHAZADO','ENTREGADO')),
    incluye_supervisor    BOOLEAN NOT NULL DEFAULT FALSE,
    observaciones         TEXT,
    creado_en             TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    -- Un único pedido por área, tipo de comida y día: evita el duplicado por
    -- doble envío del formulario.
    CONSTRAINT unico_pedido_depto_tipo_fecha
        UNIQUE (empresa_id, departamento_id, fecha, tipo_comida)
);

COMMENT ON COLUMN registros_alimentacion.incluye_supervisor IS
    'TRUE si cantidad_raciones incluye la ración del propio supervisor que registra.';

-- Bitácora de las decisiones de Recursos Humanos.
-- Sin UNIQUE sobre registro_id: se conserva el historial, no solo la última.
CREATE TABLE IF NOT EXISTS aprobaciones_rrhh (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    registro_id       UUID NOT NULL REFERENCES registros_alimentacion(id) ON DELETE CASCADE,
    usuario_rrhh_id   UUID NOT NULL REFERENCES usuarios(id),
    decision          VARCHAR(12) NOT NULL CHECK (decision IN ('APROBADO','RECHAZADO')),
    cantidad_aprobada INTEGER CHECK (cantidad_aprobada >= 0),
    observaciones     TEXT,
    decidido_en       TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

COMMENT ON COLUMN aprobaciones_rrhh.cantidad_aprobada IS
    'Cantidad finalmente autorizada. NULL = se aprobó lo solicitado sin ajuste.';

CREATE TABLE IF NOT EXISTS despachos_alimentacion (
    id                     UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    registro_id            UUID NOT NULL UNIQUE
                                REFERENCES registros_alimentacion(id) ON DELETE CASCADE,
    usuario_chef_id        UUID NOT NULL REFERENCES usuarios(id),
    cantidad_entregada     INTEGER NOT NULL CHECK (cantidad_entregada >= 0),
    temperatura_servicio_c NUMERIC(5,2),
    entregado_en           TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    observaciones          TEXT
);

-- ---------------------------------------------------------------------
-- 4. Soporte
-- ---------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS restablecimientos_contrasena (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    usuario_id UUID REFERENCES usuarios(id) ON DELETE CASCADE,
    token      VARCHAR(255) NOT NULL UNIQUE,
    expira_en  TIMESTAMPTZ  NOT NULL,
    usado      BOOLEAN      DEFAULT FALSE
);

CREATE TABLE IF NOT EXISTS auditoria_eventos (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    empresa_id   UUID NOT NULL REFERENCES empresas(id) ON DELETE CASCADE,
    usuario_id   UUID REFERENCES usuarios(id) ON DELETE SET NULL,
    accion       VARCHAR(80) NOT NULL,
    modulo       VARCHAR(60) NOT NULL,
    detalles     JSONB,
    direccion_ip VARCHAR(60),
    creado_en    TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- ---------------------------------------------------------------------
-- 5. Índices de las consultas calientes
--
-- El tablero de cocina consulta por (empresa_id, fecha) en cada refresco, que
-- ocurre cada 20 segundos por chef conectado.
-- ---------------------------------------------------------------------
CREATE INDEX IF NOT EXISTS idx_registros_empresa_fecha
    ON registros_alimentacion (empresa_id, fecha DESC);
CREATE INDEX IF NOT EXISTS idx_registros_empresa_fecha_estado
    ON registros_alimentacion (empresa_id, fecha, estado);
CREATE INDEX IF NOT EXISTS idx_usuarios_empresa_depto
    ON usuarios (empresa_id, departamento_id);
CREATE INDEX IF NOT EXISTS idx_aprobaciones_registro
    ON aprobaciones_rrhh (registro_id, decidido_en DESC);
CREATE INDEX IF NOT EXISTS idx_aprobaciones_rrhh_usuario
    ON aprobaciones_rrhh (usuario_rrhh_id, decidido_en DESC);
CREATE INDEX IF NOT EXISTS idx_auditoria_empresa_fecha
    ON auditoria_eventos (empresa_id, creado_en DESC);
CREATE INDEX IF NOT EXISTS idx_reset_expira
    ON restablecimientos_contrasena (expira_en) WHERE usado = FALSE;

-- ---------------------------------------------------------------------
-- 6. Vistas
-- ---------------------------------------------------------------------
CREATE OR REPLACE VIEW areas AS
    SELECT id, empresa_id, nombre, activo, creado_en
    FROM departamentos;

COMMENT ON VIEW areas IS
    'Alias funcional de "departamentos". Nomenclatura de negocio; el código Go usa departamentos.';

CREATE OR REPLACE VIEW v_consolidado_hoy AS
SELECT
    r.empresa_id,
    r.fecha,
    r.tipo_comida,
    d.nombre AS area,
    COALESCE(SUM(r.cantidad_raciones) FILTER (WHERE r.estado = 'APROBADO'),  0) AS aprobadas,
    COALESCE(SUM(r.cantidad_raciones) FILTER (WHERE r.estado = 'PENDIENTE'), 0) AS pendientes,
    COALESCE(SUM(r.cantidad_raciones) FILTER (WHERE r.estado = 'ENTREGADO'), 0) AS entregadas
FROM registros_alimentacion r
JOIN departamentos d ON d.id = r.departamento_id
GROUP BY r.empresa_id, r.fecha, r.tipo_comida, d.nombre;

COMMIT;

-- ---------------------------------------------------------------------
-- 7. Zona horaria de la base
--
-- El corte diario del sistema es CURRENT_DATE, evaluado en la zona de la
-- sesión. Los proveedores gestionados arrancan en UTC: sin esto, un registro
-- hecho a las 20:00 en Ecuador se guardaría con la fecha del día siguiente y
-- desaparecería del consolidado de cocina de esa jornada.
--
-- El backend ya fija la zona en su cadena de conexión (DB_TIMEZONE), así que
-- esto es una segunda línea de defensa para quien entre con psql u otra
-- herramienta. Requiere ser propietario de la base; si el proveedor no lo
-- permite, se ignora sin consecuencias para la aplicación.
-- ---------------------------------------------------------------------
DO $$
BEGIN
    EXECUTE format('ALTER DATABASE %I SET timezone = %L', current_database(), 'America/Guayaquil');
    RAISE NOTICE 'Zona horaria de la base fijada en America/Guayaquil.';
EXCEPTION WHEN insufficient_privilege THEN
    RAISE NOTICE 'Sin privilegios para fijar la zona horaria de la base; el backend la fija por conexión.';
END $$;

-- ---------------------------------------------------------------------
-- Verificación
-- ---------------------------------------------------------------------
SELECT 'tablas' AS objeto, count(*) AS total FROM information_schema.tables
    WHERE table_schema = 'public' AND table_type = 'BASE TABLE'
UNION ALL
SELECT 'vistas', count(*) FROM information_schema.views WHERE table_schema = 'public'
UNION ALL
SELECT 'índices', count(*) FROM pg_indexes WHERE schemaname = 'public';
-- Esperado: 10 tablas, 2 vistas, 25 índices
-- (10 de clave primaria + 8 de restricción única + 7 declarados arriba).
