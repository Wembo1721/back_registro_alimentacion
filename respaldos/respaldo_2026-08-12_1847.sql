--
-- PostgreSQL database dump
--

\restrict 95GT8Fd4oKCS6I42Kqe5fchazeNvu79kilflSTvPQYJHNd5KLa1Y7enfVt7McfJ

-- Dumped from database version 18.2 (Debian 18.2-1.pgdg13+1)
-- Dumped by pg_dump version 18.2 (Debian 18.2-1.pgdg13+1)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Name: uuid-ossp; Type: EXTENSION; Schema: -; Owner: -
--

CREATE EXTENSION IF NOT EXISTS "uuid-ossp" WITH SCHEMA public;


--
-- Name: EXTENSION "uuid-ossp"; Type: COMMENT; Schema: -; Owner: 
--

COMMENT ON EXTENSION "uuid-ossp" IS 'generate universally unique identifiers (UUIDs)';


SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: auditoria_eventos; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.auditoria_eventos (
    id uuid DEFAULT public.uuid_generate_v4() NOT NULL,
    empresa_id uuid NOT NULL,
    usuario_id uuid,
    accion character varying(50) NOT NULL,
    modulo character varying(50) NOT NULL,
    detalles jsonb,
    direccion_ip character varying(45),
    creado_en timestamp with time zone DEFAULT CURRENT_TIMESTAMP
);


ALTER TABLE public.auditoria_eventos OWNER TO postgres;

--
-- Name: departamentos; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.departamentos (
    id uuid DEFAULT public.uuid_generate_v4() NOT NULL,
    empresa_id uuid NOT NULL,
    nombre character varying(100) NOT NULL,
    activo boolean DEFAULT true,
    creado_en timestamp with time zone DEFAULT CURRENT_TIMESTAMP
);


ALTER TABLE public.departamentos OWNER TO postgres;

--
-- Name: despachos_alimentacion; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.despachos_alimentacion (
    id uuid DEFAULT public.uuid_generate_v4() NOT NULL,
    registro_id uuid NOT NULL,
    usuario_chef_id uuid NOT NULL,
    cantidad_entregada integer NOT NULL,
    temperatura_servicio_c numeric(4,1),
    entregado_en timestamp with time zone DEFAULT CURRENT_TIMESTAMP,
    observaciones text,
    CONSTRAINT despachos_alimentacion_cantidad_entregada_check CHECK ((cantidad_entregada >= 0))
);


ALTER TABLE public.despachos_alimentacion OWNER TO postgres;

--
-- Name: empresas; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.empresas (
    id uuid DEFAULT public.uuid_generate_v4() NOT NULL,
    nombre character varying(150) NOT NULL,
    ruc character varying(20) NOT NULL,
    activo boolean DEFAULT true,
    creado_en timestamp with time zone DEFAULT CURRENT_TIMESTAMP
);


ALTER TABLE public.empresas OWNER TO postgres;

--
-- Name: registros_alimentacion; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.registros_alimentacion (
    id uuid DEFAULT public.uuid_generate_v4() NOT NULL,
    empresa_id uuid NOT NULL,
    departamento_id uuid NOT NULL,
    usuario_supervisor_id uuid NOT NULL,
    fecha date DEFAULT CURRENT_DATE NOT NULL,
    tipo_comida character varying(20) NOT NULL,
    cantidad_raciones integer NOT NULL,
    estado character varying(20) DEFAULT 'PENDIENTE'::character varying NOT NULL,
    observaciones text,
    creado_en timestamp with time zone DEFAULT CURRENT_TIMESTAMP,
    usuario_id uuid,
    CONSTRAINT registros_alimentacion_cantidad_raciones_check CHECK ((cantidad_raciones > 0)),
    CONSTRAINT registros_alimentacion_estado_check CHECK (((estado)::text = ANY ((ARRAY['PENDIENTE'::character varying, 'APROBADO'::character varying, 'RECHAZADO'::character varying, 'ENTREGADO'::character varying])::text[]))),
    CONSTRAINT registros_alimentacion_tipo_comida_check CHECK (((tipo_comida)::text = ANY ((ARRAY['DESAYUNO'::character varying, 'ALMUERZO'::character varying, 'MERIENDA'::character varying])::text[])))
);


ALTER TABLE public.registros_alimentacion OWNER TO postgres;

--
-- Name: restablecimientos_contrasena; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.restablecimientos_contrasena (
    id uuid DEFAULT public.uuid_generate_v4() NOT NULL,
    usuario_id uuid,
    token character varying(255) NOT NULL,
    expira_en timestamp with time zone NOT NULL,
    usado boolean DEFAULT false
);


ALTER TABLE public.restablecimientos_contrasena OWNER TO postgres;

--
-- Name: roles; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.roles (
    id uuid DEFAULT public.uuid_generate_v4() NOT NULL,
    codigo character varying(30) NOT NULL,
    descripcion character varying(100)
);


ALTER TABLE public.roles OWNER TO postgres;

--
-- Name: roles_usuarios; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.roles_usuarios (
    usuario_id uuid NOT NULL,
    rol_id uuid NOT NULL
);


ALTER TABLE public.roles_usuarios OWNER TO postgres;

--
-- Name: usuarios; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.usuarios (
    id uuid DEFAULT public.uuid_generate_v4() NOT NULL,
    empresa_id uuid NOT NULL,
    nombre_completo character varying(150) NOT NULL,
    correo_electronico character varying(150) NOT NULL,
    contrasena_encriptada character varying(255),
    google_id character varying(255),
    departamento_id uuid,
    activo boolean DEFAULT true,
    creado_en timestamp with time zone DEFAULT CURRENT_TIMESTAMP,
    rol character varying(50) DEFAULT 'SUPERVISOR'::character varying
);


ALTER TABLE public.usuarios OWNER TO postgres;

--
-- Data for Name: auditoria_eventos; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.auditoria_eventos (id, empresa_id, usuario_id, accion, modulo, detalles, direccion_ip, creado_en) FROM stdin;
314d97b7-df73-49bf-b82b-decc852628e0	11111111-1111-1111-1111-111111111111	33333333-3333-3333-3333-333333333333	INICIO_SESION	AUTENTICACION	null	::1	2026-08-11 15:57:14.246414+00
df6a008d-21d1-46c3-b507-e27514e0f64f	11111111-1111-1111-1111-111111111111	33333333-3333-3333-3333-333333333333	INICIO_SESION	AUTENTICACION	{"ip": "10.42.0.85"}	10.42.0.85	2026-08-11 18:57:28.820813+00
fe3ba38c-4763-4f60-89ac-8f3566ffb3e6	11111111-1111-1111-1111-111111111111	33333333-3333-3333-3333-333333333333	INICIO_SESION	AUTENTICACION	{"ip": "10.42.0.85"}	10.42.0.85	2026-08-11 19:53:18.363093+00
c38ef514-1d67-4cad-9966-5af187aea375	11111111-1111-1111-1111-111111111111	33333333-3333-3333-3333-333333333333	INICIO_SESION	AUTENTICACION	{"ip": "10.42.0.85"}	10.42.0.85	2026-08-11 20:51:04.801143+00
0997fe0b-38e9-4f06-9052-e5c652cf8129	11111111-1111-1111-1111-111111111111	33333333-3333-3333-3333-333333333333	INICIO_SESION	AUTENTICACION	{"ip": "10.42.0.85"}	10.42.0.85	2026-08-11 20:52:33.060904+00
d1499f23-dd28-4a0a-b2fc-300f88837596	11111111-1111-1111-1111-111111111111	0bc6cd9f-4c17-41b7-a598-bd3f010dc766	INICIO_SESION	AUTENTICACION	{"ip": "10.42.0.85"}	10.42.0.85	2026-08-12 13:51:24.4397+00
64e9aa7f-d760-4dbb-8d87-5ec2a1451522	11111111-1111-1111-1111-111111111111	0bc6cd9f-4c17-41b7-a598-bd3f010dc766	INICIO_SESION	AUTENTICACION	{"ip": "10.42.0.85"}	10.42.0.85	2026-08-12 14:08:59.705604+00
9bc13884-ed9e-4ad7-b287-0f3cd18779e8	11111111-1111-1111-1111-111111111111	33333333-3333-3333-3333-333333333333	INICIO_SESION	AUTENTICACION	{"ip": "10.42.0.85"}	10.42.0.85	2026-08-12 14:57:15.684421+00
9b084c03-e9d0-46cf-a65b-f116ae7e3b41	11111111-1111-1111-1111-111111111111	33333333-3333-3333-3333-333333333333	INICIO_SESION	AUTENTICACION	{"ip": "10.42.0.85"}	10.42.0.85	2026-08-12 14:58:03.467112+00
103328c0-b95e-41d1-b409-358a6c27c027	11111111-1111-1111-1111-111111111111	0bc6cd9f-4c17-41b7-a598-bd3f010dc766	INICIO_SESION	AUTENTICACION	{"ip": "10.42.0.85"}	10.42.0.85	2026-08-12 15:04:48.271365+00
b46480d9-cdf4-4ec9-ab1e-e6116fce3f4e	11111111-1111-1111-1111-111111111111	33333333-3333-3333-3333-333333333333	INICIO_SESION	AUTENTICACION	{"ip": "10.42.0.85"}	10.42.0.85	2026-08-12 15:13:00.771192+00
385591bb-8515-43e3-880f-41011efcabc6	11111111-1111-1111-1111-111111111111	0bc6cd9f-4c17-41b7-a598-bd3f010dc766	INICIO_SESION	AUTENTICACION	{"ip": "10.42.0.85"}	10.42.0.85	2026-08-12 15:13:19.289359+00
e004051f-d115-4b24-b168-f9a87a509958	11111111-1111-1111-1111-111111111111	33333333-3333-3333-3333-333333333333	INICIO_SESION	AUTENTICACION	{"ip": "10.42.0.85"}	10.42.0.85	2026-08-12 17:27:42.649542+00
a39c15fa-3fcf-4af2-b442-0e86d4ad43f4	11111111-1111-1111-1111-111111111111	0bc6cd9f-4c17-41b7-a598-bd3f010dc766	INICIO_SESION	AUTENTICACION	{"ip": "10.42.0.85"}	10.42.0.85	2026-08-12 17:28:00.305749+00
f195f1e6-5f30-4eb6-aa0f-41dcbc7ae572	11111111-1111-1111-1111-111111111111	0bc6cd9f-4c17-41b7-a598-bd3f010dc766	INICIO_SESION	AUTENTICACION	{"ip": "10.42.0.40"}	10.42.0.40	2026-08-12 19:15:46.226679+00
e05c0d22-3917-4c7e-a774-cdec96688315	11111111-1111-1111-1111-111111111111	0bc6cd9f-4c17-41b7-a598-bd3f010dc766	INICIO_SESION	AUTENTICACION	{"ip": "10.42.0.40"}	10.42.0.40	2026-08-12 21:04:12.43204+00
2fede8d1-56e7-47aa-a677-7a0083b8ec6e	11111111-1111-1111-1111-111111111111	33333333-3333-3333-3333-333333333333	INICIO_SESION	AUTENTICACION	{"ip": "10.42.0.40"}	10.42.0.40	2026-08-12 21:05:24.080984+00
a061fd9b-9a7e-4315-adec-3dac5658eb04	11111111-1111-1111-1111-111111111111	0bc6cd9f-4c17-41b7-a598-bd3f010dc766	INICIO_SESION	AUTENTICACION	{"ip": "10.42.0.40"}	10.42.0.40	2026-08-12 21:06:01.406584+00
89d342b4-daef-4d95-a625-e728ca261c51	11111111-1111-1111-1111-111111111111	0bc6cd9f-4c17-41b7-a598-bd3f010dc766	INICIO_SESION	AUTENTICACION	{"ip": "10.42.0.40"}	10.42.0.40	2026-08-12 21:07:53.445933+00
cd13ee2c-f406-41c7-b034-e828289addd4	11111111-1111-1111-1111-111111111111	0bc6cd9f-4c17-41b7-a598-bd3f010dc766	INICIO_SESION	AUTENTICACION	{"ip": "10.42.0.40"}	10.42.0.40	2026-08-12 21:09:37.939569+00
f3774fa5-3da2-487f-935b-3fe34cd29627	11111111-1111-1111-1111-111111111111	0bc6cd9f-4c17-41b7-a598-bd3f010dc766	INICIO_SESION	AUTENTICACION	{"ip": "10.42.0.40"}	10.42.0.40	2026-08-12 21:33:26.585451+00
f025237b-4e6f-47d7-90b9-fc6b24412e74	11111111-1111-1111-1111-111111111111	0bc6cd9f-4c17-41b7-a598-bd3f010dc766	INICIO_SESION	AUTENTICACION	{"ip": "10.42.0.40"}	10.42.0.40	2026-08-12 21:42:38.213387+00
bc23fbff-0c12-4fa4-98fd-d9c1cd4722df	11111111-1111-1111-1111-111111111111	0bc6cd9f-4c17-41b7-a598-bd3f010dc766	INICIO_SESION	AUTENTICACION	{"ip": "10.42.0.40"}	10.42.0.40	2026-08-12 22:03:09.400019+00
a7e72b91-91d5-403d-a6e2-86b0f19fe46b	11111111-1111-1111-1111-111111111111	8d21014c-3ad1-473b-ae02-a3abad5fac0a	INICIO_SESION	AUTENTICACION	{"ip": "10.42.0.40"}	10.42.0.40	2026-08-12 22:07:08.205974+00
\.


--
-- Data for Name: departamentos; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.departamentos (id, empresa_id, nombre, activo, creado_en) FROM stdin;
22222222-2222-2222-2222-222222222222	11111111-1111-1111-1111-111111111111	Administración General	t	2026-08-11 13:05:31.202655+00
\.


--
-- Data for Name: despachos_alimentacion; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.despachos_alimentacion (id, registro_id, usuario_chef_id, cantidad_entregada, temperatura_servicio_c, entregado_en, observaciones) FROM stdin;
8e659b8e-9ade-4a9c-9815-a6518ff0054b	7cff3210-459a-40ff-9809-26c2193f4ee8	33333333-3333-3333-3333-333333333333	20	65.5	2026-08-11 15:50:09.417592+00	Entregado a conformidad
\.


--
-- Data for Name: empresas; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.empresas (id, nombre, ruc, activo, creado_en) FROM stdin;
11111111-1111-1111-1111-111111111111	Fiorentina Flowers	1790000000001	t	2026-08-11 13:05:27.059615+00
\.


--
-- Data for Name: registros_alimentacion; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.registros_alimentacion (id, empresa_id, departamento_id, usuario_supervisor_id, fecha, tipo_comida, cantidad_raciones, estado, observaciones, creado_en, usuario_id) FROM stdin;
3d789be9-0622-45e7-b2df-3b80b19399d3	11111111-1111-1111-1111-111111111111	22222222-2222-2222-2222-222222222222	33333333-3333-3333-3333-333333333333	2026-08-11	ALMUERZO	35	APROBADO	Aprobado por Recursos Humanos	2026-08-11 15:39:44.683053+00	\N
7cff3210-459a-40ff-9809-26c2193f4ee8	11111111-1111-1111-1111-111111111111	22222222-2222-2222-2222-222222222222	33333333-3333-3333-3333-333333333333	2026-08-11	DESAYUNO	20	ENTREGADO	Listo para entrega	2026-08-11 15:49:51.514578+00	\N
0af4b30a-3c3a-4dcc-ae5d-cedb9e264e10	11111111-1111-1111-1111-111111111111	22222222-2222-2222-2222-222222222222	0bc6cd9f-4c17-41b7-a598-bd3f010dc766	2026-08-12	ALMUERZO	50	PENDIENTE		2026-08-12 21:44:19.186046+00	\N
3d921c63-4124-4cf1-bcb0-f799fdd890ce	11111111-1111-1111-1111-111111111111	22222222-2222-2222-2222-222222222222	0bc6cd9f-4c17-41b7-a598-bd3f010dc766	2026-08-12	MERIENDA	10	PENDIENTE		2026-08-12 21:44:58.638455+00	\N
\.


--
-- Data for Name: restablecimientos_contrasena; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.restablecimientos_contrasena (id, usuario_id, token, expira_en, usado) FROM stdin;
f3612aca-c8ba-4f0b-bad9-7f9e300a4b54	33333333-3333-3333-3333-333333333333	45a0b889ae2112cd5e30b043c0f619d7	2026-08-11 14:59:24.067162+00	f
dc710975-713b-4fd3-b145-c9079d7bb5a1	33333333-3333-3333-3333-333333333333	90058dfe8bed643454853bd60650fe55	2026-08-11 14:59:40.336358+00	f
2cf817da-31da-4305-9b4c-71bc5242d62d	33333333-3333-3333-3333-333333333333	2fa2c0bd2de9787a847ac2cb753298fc	2026-08-11 15:48:05.275626+00	t
f2ff766d-f67d-440c-b4bd-3358eaf542d9	0bc6cd9f-4c17-41b7-a598-bd3f010dc766	dabcd73e745720fedb32d918e43b77d1	2026-08-12 14:18:13.875917+00	t
ca221132-8609-47c3-9585-58b840f1eb00	8d21014c-3ad1-473b-ae02-a3abad5fac0a	5ffe43acea25c75d2400930bea554b76	2026-08-12 22:19:01.850244+00	t
\.


--
-- Data for Name: roles; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.roles (id, codigo, descripcion) FROM stdin;
a0e45356-4359-42d5-a8ae-027f410cd1cc	SUPERADMIN_SAAS	Administrador Global de la Plataforma SaaS
f8fd4082-1621-4e97-8fb7-18d63ea3179d	ADMINISTRADOR	Administrador de la Empresa Cliente
f46d0f19-7603-4ada-b12a-22dcf64d0e2a	RECURSOS_HUMANOS	Supervisión y Aprobación de Alimentación
0021d3fc-fe6a-4a38-b672-10320b8af8d6	SUPERVISOR	Registro de Alimentación de Trabajadores
a1909ce7-6da6-4b63-8307-4cf407048805	CHEF	Visualización Consolidada en Cocina
\.


--
-- Data for Name: roles_usuarios; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.roles_usuarios (usuario_id, rol_id) FROM stdin;
33333333-3333-3333-3333-333333333333	f8fd4082-1621-4e97-8fb7-18d63ea3179d
de45470b-b667-41c5-8843-4b73060a9e45	0021d3fc-fe6a-4a38-b672-10320b8af8d6
0bc6cd9f-4c17-41b7-a598-bd3f010dc766	0021d3fc-fe6a-4a38-b672-10320b8af8d6
8d21014c-3ad1-473b-ae02-a3abad5fac0a	a1909ce7-6da6-4b63-8307-4cf407048805
\.


--
-- Data for Name: usuarios; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.usuarios (id, empresa_id, nombre_completo, correo_electronico, contrasena_encriptada, google_id, departamento_id, activo, creado_en, rol) FROM stdin;
33333333-3333-3333-3333-333333333333	11111111-1111-1111-1111-111111111111	Admin Fiorentina	admin@fiorentina.com	$2a$12$EdUMTiMuN06gc3adThkaJuwcgtt8zuWoV8O4NcK68.PtLSbt81EJi	\N	22222222-2222-2222-2222-222222222222	t	2026-08-11 13:05:36.097902+00	SUPERVISOR
de45470b-b667-41c5-8843-4b73060a9e45	11111111-1111-1111-1111-111111111111	Juan Perez - Supervisor	supervisor@fiorentina.com	$2a$12$MW3ocjjiMRKrPuY.6djtnug9mwo/cSqA6O7L5UCJ3v.gfF3ymmoWK	\N	22222222-2222-2222-2222-222222222222	t	2026-08-11 15:34:20.931438+00	SUPERVISOR
0bc6cd9f-4c17-41b7-a598-bd3f010dc766	11111111-1111-1111-1111-111111111111	Cinthia Salazar	cfchimarro@gmail.com	$2a$12$tPwGQKGZhB7oUI9onp8fdun6RzUPKLD1.ISTB3dJ.Groj/LKknMkC	\N	\N	t	2026-08-11 21:06:58.984958+00	SUPERVISOR
8d21014c-3ad1-473b-ae02-a3abad5fac0a	11111111-1111-1111-1111-111111111111	Chef de Pruebas	cocina.prueba@empresa.local	$2a$12$dTqUWfeMU7gzGi1uqXTUI.BHsbAn.XquJ6RDMVeCmQZc/nsMFdJCi	\N	\N	t	2026-08-12 21:58:39.928812+00	CHEF
\.


--
-- Name: auditoria_eventos auditoria_eventos_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.auditoria_eventos
    ADD CONSTRAINT auditoria_eventos_pkey PRIMARY KEY (id);


--
-- Name: departamentos departamentos_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.departamentos
    ADD CONSTRAINT departamentos_pkey PRIMARY KEY (id);


--
-- Name: despachos_alimentacion despachos_alimentacion_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.despachos_alimentacion
    ADD CONSTRAINT despachos_alimentacion_pkey PRIMARY KEY (id);


--
-- Name: despachos_alimentacion despachos_alimentacion_registro_id_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.despachos_alimentacion
    ADD CONSTRAINT despachos_alimentacion_registro_id_key UNIQUE (registro_id);


--
-- Name: empresas empresas_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.empresas
    ADD CONSTRAINT empresas_pkey PRIMARY KEY (id);


--
-- Name: empresas empresas_ruc_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.empresas
    ADD CONSTRAINT empresas_ruc_key UNIQUE (ruc);


--
-- Name: registros_alimentacion registros_alimentacion_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.registros_alimentacion
    ADD CONSTRAINT registros_alimentacion_pkey PRIMARY KEY (id);


--
-- Name: restablecimientos_contrasena restablecimientos_contrasena_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.restablecimientos_contrasena
    ADD CONSTRAINT restablecimientos_contrasena_pkey PRIMARY KEY (id);


--
-- Name: restablecimientos_contrasena restablecimientos_contrasena_token_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.restablecimientos_contrasena
    ADD CONSTRAINT restablecimientos_contrasena_token_key UNIQUE (token);


--
-- Name: roles roles_codigo_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.roles
    ADD CONSTRAINT roles_codigo_key UNIQUE (codigo);


--
-- Name: roles roles_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.roles
    ADD CONSTRAINT roles_pkey PRIMARY KEY (id);


--
-- Name: roles_usuarios roles_usuarios_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.roles_usuarios
    ADD CONSTRAINT roles_usuarios_pkey PRIMARY KEY (usuario_id, rol_id);


--
-- Name: departamentos unico_depto_por_empresa; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.departamentos
    ADD CONSTRAINT unico_depto_por_empresa UNIQUE (empresa_id, nombre);


--
-- Name: registros_alimentacion unico_pedido_depto_tipo_fecha; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.registros_alimentacion
    ADD CONSTRAINT unico_pedido_depto_tipo_fecha UNIQUE (empresa_id, departamento_id, fecha, tipo_comida);


--
-- Name: usuarios usuarios_correo_electronico_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.usuarios
    ADD CONSTRAINT usuarios_correo_electronico_key UNIQUE (correo_electronico);


--
-- Name: usuarios usuarios_google_id_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.usuarios
    ADD CONSTRAINT usuarios_google_id_key UNIQUE (google_id);


--
-- Name: usuarios usuarios_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.usuarios
    ADD CONSTRAINT usuarios_pkey PRIMARY KEY (id);


--
-- Name: idx_auditoria_empresa_fecha; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_auditoria_empresa_fecha ON public.auditoria_eventos USING btree (empresa_id, creado_en DESC);


--
-- Name: auditoria_eventos auditoria_eventos_empresa_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.auditoria_eventos
    ADD CONSTRAINT auditoria_eventos_empresa_id_fkey FOREIGN KEY (empresa_id) REFERENCES public.empresas(id) ON DELETE CASCADE;


--
-- Name: auditoria_eventos auditoria_eventos_usuario_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.auditoria_eventos
    ADD CONSTRAINT auditoria_eventos_usuario_id_fkey FOREIGN KEY (usuario_id) REFERENCES public.usuarios(id) ON DELETE SET NULL;


--
-- Name: departamentos departamentos_empresa_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.departamentos
    ADD CONSTRAINT departamentos_empresa_id_fkey FOREIGN KEY (empresa_id) REFERENCES public.empresas(id) ON DELETE CASCADE;


--
-- Name: despachos_alimentacion despachos_alimentacion_registro_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.despachos_alimentacion
    ADD CONSTRAINT despachos_alimentacion_registro_id_fkey FOREIGN KEY (registro_id) REFERENCES public.registros_alimentacion(id) ON DELETE CASCADE;


--
-- Name: despachos_alimentacion despachos_alimentacion_usuario_chef_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.despachos_alimentacion
    ADD CONSTRAINT despachos_alimentacion_usuario_chef_id_fkey FOREIGN KEY (usuario_chef_id) REFERENCES public.usuarios(id);


--
-- Name: registros_alimentacion registros_alimentacion_departamento_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.registros_alimentacion
    ADD CONSTRAINT registros_alimentacion_departamento_id_fkey FOREIGN KEY (departamento_id) REFERENCES public.departamentos(id);


--
-- Name: registros_alimentacion registros_alimentacion_empresa_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.registros_alimentacion
    ADD CONSTRAINT registros_alimentacion_empresa_id_fkey FOREIGN KEY (empresa_id) REFERENCES public.empresas(id) ON DELETE CASCADE;


--
-- Name: registros_alimentacion registros_alimentacion_usuario_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.registros_alimentacion
    ADD CONSTRAINT registros_alimentacion_usuario_id_fkey FOREIGN KEY (usuario_id) REFERENCES public.usuarios(id);


--
-- Name: registros_alimentacion registros_alimentacion_usuario_supervisor_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.registros_alimentacion
    ADD CONSTRAINT registros_alimentacion_usuario_supervisor_id_fkey FOREIGN KEY (usuario_supervisor_id) REFERENCES public.usuarios(id);


--
-- Name: restablecimientos_contrasena restablecimientos_contrasena_usuario_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.restablecimientos_contrasena
    ADD CONSTRAINT restablecimientos_contrasena_usuario_id_fkey FOREIGN KEY (usuario_id) REFERENCES public.usuarios(id) ON DELETE CASCADE;


--
-- Name: roles_usuarios roles_usuarios_rol_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.roles_usuarios
    ADD CONSTRAINT roles_usuarios_rol_id_fkey FOREIGN KEY (rol_id) REFERENCES public.roles(id) ON DELETE CASCADE;


--
-- Name: roles_usuarios roles_usuarios_usuario_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.roles_usuarios
    ADD CONSTRAINT roles_usuarios_usuario_id_fkey FOREIGN KEY (usuario_id) REFERENCES public.usuarios(id) ON DELETE CASCADE;


--
-- Name: usuarios usuarios_departamento_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.usuarios
    ADD CONSTRAINT usuarios_departamento_id_fkey FOREIGN KEY (departamento_id) REFERENCES public.departamentos(id);


--
-- Name: usuarios usuarios_empresa_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.usuarios
    ADD CONSTRAINT usuarios_empresa_id_fkey FOREIGN KEY (empresa_id) REFERENCES public.empresas(id) ON DELETE CASCADE;


--
-- PostgreSQL database dump complete
--

\unrestrict 95GT8Fd4oKCS6I42Kqe5fchazeNvu79kilflSTvPQYJHNd5KLa1Y7enfVt7McfJ

