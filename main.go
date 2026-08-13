// Sistema de Alimentación · Fiorentina Flowers
//
// Composition root: resuelve el entorno, abre la base de datos, construye
// repositorios → servicios → controladores y registra las rutas.
// La dirección de las dependencias es siempre hacia abajo; ninguna capa
// inferior conoce a la superior.
package main

import (
	"log"
	"strings"

	"backend-alimentacion/configuracion"
	"backend-alimentacion/controladores"
	"backend-alimentacion/middlewares"
	"backend-alimentacion/repositorios"
	"backend-alimentacion/seguridad"
	"backend-alimentacion/servicios"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Entorno
	configuracion.CargarArchivoEnv(".env")
	modoGin := configuracion.ObtenerEnv("GIN_MODE", "debug")
	esProduccion := modoGin == "release"

	seguridad.ClaveSecretaJWT = []byte(
		configuracion.RequerirEnv("JWT_SECRET", "ClaveSecretaDesarrollo2026", esProduccion),
	)

	// 2. Base de datos y verificación del esquema
	db := configuracion.InicializarBaseDatos(esProduccion)
	defer db.Close()
	configuracion.VerificarEsquema(db)

	// 3. Repositorios → Servicios
	auditoriaRepo := repositorios.NuevoAuditoriaRepositorio(db)
	alimentacionRepo := repositorios.NuevoAlimentacionRepositorio(db)
	cocinaRepo := repositorios.NuevoCocinaRepositorio(db)
	usuarioRepo := repositorios.NuevoUsuarioRepositorio(db)

	alimentacionServicio := servicios.NuevoAlimentacionServicio(alimentacionRepo, auditoriaRepo)
	cocinaServicio := servicios.NuevoCocinaServicio(cocinaRepo, auditoriaRepo)
	usuarioServicio := servicios.NuevoUsuarioServicio(usuarioRepo, auditoriaRepo)

	// 4. Controladores
	//    alimentacion, cocina y usuarios ya están en capas; auth conserva
	//    *sql.DB para el login y el restablecimiento, y delega el alta de
	//    usuarios en el servicio.
	authControlador := &controladores.AuthControlador{DB: db, Usuarios: usuarioServicio}
	repControlador := &controladores.ReporteControlador{DB: db}
	deptoControlador := controladores.NewDepartamentoControlador(db)
	alimControlador := controladores.NuevoAlimentacionControlador(alimentacionServicio)
	cocinaControlador := controladores.NuevoCocinaControlador(cocinaServicio)
	usrControlador := controladores.NuevoUsuarioControlador(usuarioServicio)

	// 5. Servidor
	gin.SetMode(modoGin)
	r := gin.Default()
	if err := r.SetTrustedProxies(nil); err != nil {
		log.Fatalf("Error configurando proxies de confianza: %v", err)
	}

	// Necesario para la build Web de Flutter. En release el valor por defecto
	// es vacío: ningún origen cruzado se admite mientras no se declare.
	origenPorDefecto := "*"
	if esProduccion {
		origenPorDefecto = ""
	}
	r.Use(middlewares.CORS(strings.Split(configuracion.ObtenerEnv("CORS_ORIGENES", origenPorDefecto), ",")))

	// 6. Rutas públicas
	rutasAuth := r.Group("/api/v1/auth")
	{
		rutasAuth.POST("/login", authControlador.Login)
		rutasAuth.POST("/restablecer-contrasena/solicitar", authControlador.SolicitarReset)
		rutasAuth.POST("/restablecer-contrasena/confirmar", authControlador.ConfirmarReset)
		// /auth/registro NO está aquí: dar de alta usuarios es una acción
		// administrativa. Siendo pública, cualquiera con acceso de red podía
		// crearse una cuenta ADMINISTRADOR indicando el rol en el cuerpo.
	}

	// 7. Rutas protegidas (JWT + Multi-Tenant + RBAC)
	rutasProtegidas := r.Group("/api/v1")
	rutasProtegidas.Use(middlewares.AutenticarJWT())
	{
		rutasProtegidas.GET("/usuarios/departamentos",
			middlewares.RequerirRol("SUPERVISOR", "ADMINISTRADOR", "RECURSOS_HUMANOS", "CHEF"),
			deptoControlador.ListarDepartamentos,
		)

		// Alta de usuarios: misma URL de antes para no romper la app, ahora
		// exigiendo token de administrador.
		rutasProtegidas.POST("/auth/registro",
			middlewares.RequerirRol("ADMINISTRADOR", "SUPERADMIN_SAAS"),
			authControlador.RegistrarUsuario,
		)

		// Gestión de personal. Todas las salvaguardas (último administrador,
		// operaciones sobre uno mismo, escalada de privilegios) están en
		// UsuarioServicio, no aquí.
		adminGroup := rutasProtegidas.Group("/usuarios")
		adminGroup.Use(middlewares.RequerirRol("ADMINISTRADOR", "SUPERADMIN_SAAS"))
		{
			adminGroup.POST("", usrControlador.CrearUsuario)
			adminGroup.GET("", usrControlador.ListarUsuarios)
			adminGroup.PATCH("/:id", usrControlador.ModificarUsuario)
			adminGroup.PATCH("/:id/estado", usrControlador.CambiarEstadoUsuario)
			adminGroup.DELETE("/:id", usrControlador.EliminarUsuario)
			adminGroup.POST("/:id/delegar", usrControlador.DelegarAdministracion)
		}

		alimGroup := rutasProtegidas.Group("/alimentacion")
		{
			alimGroup.POST("",
				middlewares.RequerirRol("SUPERVISOR", "ADMINISTRADOR", "RECURSOS_HUMANOS"),
				alimControlador.RegistrarRaciones)

			alimGroup.GET("",
				middlewares.RequerirRol("SUPERVISOR", "ADMINISTRADOR", "RECURSOS_HUMANOS", "CHEF"),
				alimControlador.ListarRegistros)

			// Pedidos de hoy del área propia: el supervisor comprueba aquí
			// si ya se los aprobaron.
			alimGroup.GET("/mis-pedidos",
				middlewares.RequerirRol("SUPERVISOR", "ADMINISTRADOR", "RECURSOS_HUMANOS"),
				alimControlador.MisPedidosHoy)

			// Bandeja de aprobación del día para RRHH.
			alimGroup.GET("/pendientes",
				middlewares.RequerirRol("RECURSOS_HUMANOS", "ADMINISTRADOR"),
				alimControlador.ListarPendientes)

			alimGroup.PATCH("/:id/estado",
				middlewares.RequerirRol("RECURSOS_HUMANOS", "ADMINISTRADOR"),
				alimControlador.CambiarEstado)
		}

		cocinaGroup := rutasProtegidas.Group("/cocina")
		cocinaGroup.Use(middlewares.RequerirRol("CHEF", "ADMINISTRADOR"))
		{
			// Tablero principal: totales agregados por tipo de comida.
			cocinaGroup.GET("/consolidado-hoy", cocinaControlador.ObtenerConsolidadoHoy)
			cocinaGroup.GET("/resumen-hoy", cocinaControlador.ObtenerResumenHoy)
			cocinaGroup.POST("/despacho/:id", cocinaControlador.RegistrarDespacho)
		}

		repGroup := rutasProtegidas.Group("/reportes")
		repGroup.Use(middlewares.RequerirRol("ADMINISTRADOR", "RECURSOS_HUMANOS", "SUPERADMIN_SAAS"))
		{
			repGroup.GET("/consolidado-departamentos", repControlador.ConsolidadoPorDepartamento)
			repGroup.GET("/auditoria", repControlador.ListarAuditoria)
		}
	}

	// 8. Arranque
	puerto := configuracion.ObtenerEnv("PORT", "8080")
	log.Printf("Servidor corriendo en el puerto :%s (modo %s)", puerto, modoGin)
	if err := r.Run(":" + puerto); err != nil {
		log.Fatalf("Error iniciando servidor HTTP: %v", err)
	}
}
