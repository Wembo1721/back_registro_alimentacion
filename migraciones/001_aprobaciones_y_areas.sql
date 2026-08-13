-- =====================================================================
-- Fiorentina Flowers · Sistema de Alimentación
-- Migración 001 — Trazabilidad de aprobaciones RRHH, áreas y consolidado
--
-- Aditiva e idempotente. No modifica ni elimina datos existentes.
-- Rollback al final del archivo (comentado).
--
-- Aplicar:
--   docker exec postgres pg_dump -U postgres -d alimentacion > respaldo_$(date +%F_%H%M).sql
--   docker exec -i postgres psql -U postgres -d alimentacion -v ON_ERROR_STOP=1 \
--       < migraciones/001_aprobaciones_y_areas.sql
--
-- El backend verifica esta migración al arrancar y aborta con un mensaje
-- explícito si no está aplicada (configuracion.VerificarEsquema).
-- =====================================================================

BEGIN;

-- ---------------------------------------------------------------------
-- 1. Trazabilidad de las decisiones de RRHH
--
-- Hasta ahora la aprobación solo mutaba registros_alimentacion.estado, sin
-- dejar rastro de quién decidió, cuándo, ni si ajustó la cantidad solicitada.
-- Sin UNIQUE sobre registro_id: se conserva el historial completo de
-- decisiones, no solo la última.
-- ---------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS aprobaciones_rrhh (
    id                UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    registro_id       UUID NOT NULL REFERENCES registros_alimentacion(id) ON DELETE CASCADE,
    usuario_rrhh_id   UUID NOT NULL REFERENCES usuarios(id),
    decision          VARCHAR(12) NOT NULL CHECK (decision IN ('APROBADO','RECHAZADO')),
    cantidad_aprobada INTEGER CHECK (cantidad_aprobada >= 0),
    observaciones     TEXT,
    decidido_en       TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

COMMENT ON TABLE  aprobaciones_rrhh IS
    'Bitácora de decisiones de Recursos Humanos sobre cada registro de alimentación.';
COMMENT ON COLUMN aprobaciones_rrhh.cantidad_aprobada IS
    'Cantidad finalmente autorizada. NULL = se aprobó la cantidad solicitada sin ajuste.';

CREATE INDEX IF NOT EXISTS idx_aprobaciones_registro
    ON aprobaciones_rrhh (registro_id, decidido_en DESC);
CREATE INDEX IF NOT EXISTS idx_aprobaciones_rrhh_usuario
    ON aprobaciones_rrhh (usuario_rrhh_id, decidido_en DESC);

-- ---------------------------------------------------------------------
-- 2. El supervisor puede incluirse en el registro de su área
-- ---------------------------------------------------------------------
ALTER TABLE registros_alimentacion
    ADD COLUMN IF NOT EXISTS incluye_supervisor BOOLEAN NOT NULL DEFAULT FALSE;

COMMENT ON COLUMN registros_alimentacion.incluye_supervisor IS
    'TRUE si cantidad_raciones incluye la ración del propio supervisor que registra.';

-- ---------------------------------------------------------------------
-- 3. Vista de compatibilidad: la UI habla de "Áreas", la BD de "departamentos"
-- ---------------------------------------------------------------------
CREATE OR REPLACE VIEW areas AS
    SELECT id, empresa_id, nombre, activo, creado_en
    FROM departamentos;

COMMENT ON VIEW areas IS
    'Alias funcional de "departamentos". Nomenclatura de negocio; el código Go usa departamentos.';

-- ---------------------------------------------------------------------
-- 4. Consolidado diario que consume la cocina
-- ---------------------------------------------------------------------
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

-- ---------------------------------------------------------------------
-- 5. Índices para las consultas calientes
--
-- El tablero de cocina refresca cada 20 s por chef conectado y filtra
-- siempre por (empresa_id, fecha). Sin índice es un sequential scan que
-- crece de forma lineal con el histórico.
-- ---------------------------------------------------------------------
CREATE INDEX IF NOT EXISTS idx_registros_empresa_fecha
    ON registros_alimentacion (empresa_id, fecha DESC);

CREATE INDEX IF NOT EXISTS idx_registros_empresa_fecha_estado
    ON registros_alimentacion (empresa_id, fecha, estado);

CREATE INDEX IF NOT EXISTS idx_usuarios_empresa_depto
    ON usuarios (empresa_id, departamento_id);

CREATE INDEX IF NOT EXISTS idx_reset_expira
    ON restablecimientos_contrasena (expira_en) WHERE usado = FALSE;

-- ---------------------------------------------------------------------
-- 6. Columnas obsoletas — se marcan ahora, se eliminan en la migración 002
--
-- No se eliminan hoy: DROP COLUMN es irreversible y ninguna bloquea un
-- requisito. Ningún archivo .go las lee.
-- ---------------------------------------------------------------------
COMMENT ON COLUMN usuarios.rol IS
    'OBSOLETA (001): la fuente de verdad de roles es roles_usuarios. No leer. Eliminar en 002.';
COMMENT ON COLUMN registros_alimentacion.usuario_id IS
    'OBSOLETA (001): redundante con usuario_supervisor_id. Eliminar en 002.';

COMMIT;

-- =====================================================================
-- SEMILLA DE DEMOSTRACIÓN
--
-- El valor del sistema es el consolidado POR ÁREA y hoy solo existe
-- "Administración General": con un único área no hay nada que consolidar.
-- Bloque independiente: si no se desea sembrar, no ejecutar desde aquí.
-- =====================================================================

BEGIN;

INSERT INTO departamentos (empresa_id, nombre)
SELECT e.id, a.nombre
FROM empresas e
CROSS JOIN (VALUES
    ('Cultivo'),
    ('Poscosecha'),
    ('Mantenimiento'),
    ('Logística'),
    ('Administración General')
) AS a(nombre)
ON CONFLICT (empresa_id, nombre) DO NOTHING;

-- Todo supervisor necesita área: al tomarse el área del token, un supervisor
-- sin departamento_id queda bloqueado para registrar (el backend responde 409).
UPDATE usuarios u
SET departamento_id = (
        SELECT d.id FROM departamentos d
        WHERE d.empresa_id = u.empresa_id AND d.nombre = 'Cultivo'
    )
WHERE u.departamento_id IS NULL
  AND EXISTS (
        SELECT 1 FROM roles_usuarios ru
        JOIN roles r ON r.id = ru.rol_id
        WHERE ru.usuario_id = u.id AND r.codigo = 'SUPERVISOR'
    );

COMMIT;

-- =====================================================================
-- VERIFICACIÓN
-- =====================================================================
-- \dt aprobaciones_rrhh
-- \dv
-- SELECT nombre FROM areas ORDER BY nombre;
-- SELECT correo_electronico, departamento_id FROM usuarios WHERE departamento_id IS NULL;
-- SELECT * FROM v_consolidado_hoy WHERE fecha = CURRENT_DATE;

-- =====================================================================
-- ROLLBACK
-- =====================================================================
-- BEGIN;
-- DROP VIEW  IF EXISTS v_consolidado_hoy;
-- DROP VIEW  IF EXISTS areas;
-- DROP TABLE IF EXISTS aprobaciones_rrhh;
-- ALTER TABLE registros_alimentacion DROP COLUMN IF EXISTS incluye_supervisor;
-- DROP INDEX IF EXISTS idx_registros_empresa_fecha;
-- DROP INDEX IF EXISTS idx_registros_empresa_fecha_estado;
-- DROP INDEX IF EXISTS idx_usuarios_empresa_depto;
-- DROP INDEX IF EXISTS idx_reset_expira;
-- COMMIT;
