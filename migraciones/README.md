# Migraciones

| Archivo | Cuándo se usa |
|---|---|
| `000_esquema_completo.sql` | Base **nueva y vacía**: Aiven, QA, un equipo de desarrollo recién montado. Crea todo el esquema, incluido lo que aporta la 001 |
| `010_semilla_inicial.sql` | Después de la 000. Roles, empresa, áreas y la cuenta de administrador inicial |
| `001_aprobaciones_y_areas.sql` | **Solo** para la base local `alimentacion`, que ya existía antes del proyecto. Es un delta, no un instalador. Ya está aplicada |

Sobre una base creada con la 000, ejecutar la 001 no hace nada: es idempotente y no encuentra
objetos que añadir. No es necesario, pero tampoco molesta.

---

## Despliegue en Aiven

### 1. Crear el servicio

En la consola de Aiven, *Create service* → **PostgreSQL**. Cualquier plan sirve para pruebas;
elegir la región más cercana a los usuarios (para Ecuador, `aws-us-east-1` o `gcp-southamerica-east1`
dan la menor latencia). Anotar de *Connection information*: host, puerto, usuario (`avnadmin`),
contraseña y nombre de la base (`defaultdb`).

Descargar también el **CA Certificate** de esa misma pantalla: hace falta para `verify-full`.

### 2. Crear el esquema

```bash
export PGPASSWORD='la-contraseña-de-aiven'
CONN="host=xxx.aivencloud.com port=12345 user=avnadmin dbname=defaultdb sslmode=require"

psql "$CONN" -v ON_ERROR_STOP=1 -f migraciones/000_esquema_completo.sql
```

Debe terminar con **10 tablas, 2 vistas y 25 índices**. Si aparece un aviso de que no se pudo fijar
la zona horaria de la base, no es un problema: el backend la fija en cada conexión.

### 3. Datos iniciales

```bash
psql "$CONN" -v ON_ERROR_STOP=1 \
     -v empresa_nombre="Fiorentina Flowers S.A." \
     -v empresa_ruc="1790012345001" \
     -v admin_nombre="Nombre del Administrador" \
     -v admin_correo="administrador@fiorentina.com" \
     -v admin_clave="UnaClaveLargaYUnica" \
     -f migraciones/010_semilla_inicial.sql
```

Antes de ejecutarlo, **ajustar la lista de áreas** del paso 3 del script a las reales de la empresa:
cada supervisor necesita la suya para poder registrar.

La contraseña se cifra con bcrypt dentro de PostgreSQL, así que no queda en claro en ningún archivo
de la aplicación — pero sí queda en el historial de la terminal. Cambiarla desde la app tras el
primer inicio de sesión.

A partir de aquí, el resto del personal se da de alta **desde la aplicación**, que aplica las
validaciones que el SQL no conoce: área obligatoria para supervisores, sin escalada a
`SUPERADMIN_SAAS`, sin dejar la empresa sin administradores.

### 4. Apuntar el backend

```bash
cp .env.cloud.ejemplo .env.cloud     # rellenar con los datos de Aiven
set -a; . ./.env.cloud; set +a
go run .
```

El arranque debe mostrar `[ESQUEMA] Migración 001 verificada.` Si en su lugar pide aplicar la
migración, es que la 000 no llegó a ejecutarse en esa base.

### 5. Apuntar la app

```bash
cd ../app_fiorentina
flutter build web --release --dart-define=API_BASE_URL=https://api.fiorentina.com/api/v1
flutter build apk --release --dart-define=API_BASE_URL=https://api.fiorentina.com/api/v1
```

`API_BASE_URL` debe estar incluida en `CORS_ORIGENES` del backend para la versión web. La app móvil
no se ve afectada por CORS, así que un fallo de configuración aquí solo se manifiesta en el portal.

---

## Particularidades de un PostgreSQL gestionado

**Sin extensiones obligatorias.** El esquema local usa `uuid_generate_v4()` de `uuid-ossp`; la 000
usa `gen_random_uuid()`, que está en el núcleo desde PostgreSQL 13. Genera el mismo tipo de UUID y
evita depender de que el proveedor permita la extensión. La semilla sí pide `pgcrypto` para cifrar
la contraseña del administrador; Aiven lo permite, y si algún proveedor no lo hiciera, el propio
script explica cómo generar el hash fuera con `go run ./cmd/hashclave`.

**TLS obligatorio.** Aiven rechaza las conexiones sin cifrar. `DB_SSLMODE=require` cifra el tráfico
pero no comprueba la identidad del servidor; `verify-full` sí, y necesita `DB_SSLROOTCERT` apuntando
al certificado de la consola. Para usuarios finales, `verify-full`.

**El servidor corre en UTC.** Es la causa de un fallo silencioso: `CURRENT_DATE` se evalúa en la
zona de la sesión, así que un pedido registrado a las 20:00 en Ecuador quedaría con la fecha del día
siguiente y desaparecería del consolidado de cocina de esa jornada. El backend lo resuelve fijando
`DB_TIMEZONE` en la cadena de conexión, y la 000 intenta además fijarlo en la base.

**Latencia.** Con la base en la nube, cada consulta paga el viaje de ida y vuelta. El tablero de
cocina refresca cada 20 segundos y los índices de la 000 cubren esa consulta, así que la carga es
trivial; pero si la región queda lejos, se notará en el tiempo de respuesta antes que en el
servidor.

---

## Verificación posterior

```sql
-- Objetos creados
SELECT table_name FROM information_schema.tables
 WHERE table_schema='public' ORDER BY 1;

-- Zona horaria efectiva de la sesión
SHOW timezone;

-- El administrador quedó con su rol y la clave cifrada
SELECT u.correo_electronico, string_agg(r.codigo, ',') AS roles,
       u.contrasena_encriptada LIKE '$2%' AS bcrypt
FROM usuarios u
JOIN roles_usuarios ru ON ru.usuario_id = u.id
JOIN roles r ON r.id = ru.rol_id
GROUP BY 1, 3;
```

---

## Qué se probó

Los dos scripts se ejecutaron sobre una base PostgreSQL vacía y recién creada, y sobre ella se
recorrió el ciclo completo: el administrador dio de alta un supervisor con área, el supervisor
registró un pedido, se aprobó, el supervisor vio el cambio de estado, la cocina lo recibió en su
consolidado y los tres eventos quedaron en la auditoría. También se comprobó que **el hash bcrypt
que genera `pgcrypto` lo acepta el `bcrypt` de Go**, que era el punto con más probabilidad de fallar
al crear la cuenta inicial por SQL.

**No se probaron contra Aiven**, porque no hay credenciales de ese servicio en este entorno. Lo
verificado es que los scripts funcionan sobre PostgreSQL sin depender de extensiones ni de
privilegios de superusuario, que es lo que los hace aptos para un servicio gestionado. Los puntos
que solo pueden confirmarse allí son la conectividad TLS (`verify-full` con el certificado) y que el
proveedor permita `CREATE EXTENSION pgcrypto`.
