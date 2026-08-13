// Package modelos contiene las estructuras de dominio y los DTO de entrada/salida.
// No conoce HTTP ni SQL: solo describe la forma de los datos.
package modelos

// --- Entrada ---

// NuevoRegistro es lo que envía el cliente al registrar raciones.
//
// No incluye departamento_id de forma obligatoria: el área proviene del claim
// del token. Solo RRHH y ADMINISTRADOR pueden registrar para un área distinta
// a la propia, y para eso envían DepartamentoID explícitamente.
type NuevoRegistro struct {
	TipoComida        string `json:"tipo_comida" binding:"required,oneof=DESAYUNO ALMUERZO MERIENDA"`
	CantidadRaciones  int    `json:"cantidad_raciones" binding:"required,gt=0"`
	IncluyeSupervisor bool   `json:"incluye_supervisor"`
	Observaciones     string `json:"observaciones"`
	DepartamentoID    string `json:"departamento_id"`
}

// DecisionRRHH es el cuerpo de PATCH /alimentacion/:id/estado.
//
// La clave JSON sigue siendo "estado" para no romper los clientes existentes.
// CantidadAprobada es un puntero: nil significa "se aprueba lo solicitado",
// distinto de 0, que sería una aprobación por cantidad cero.
type DecisionRRHH struct {
	Estado           string `json:"estado" binding:"required,oneof=APROBADO RECHAZADO"`
	CantidadAprobada *int   `json:"cantidad_aprobada" binding:"omitempty,gte=0"`
	Observaciones    string `json:"observaciones"`
}

// NuevoDespacho registra la entrega real de las raciones preparadas.
type NuevoDespacho struct {
	CantidadEntregada    int     `json:"cantidad_entregada" binding:"omitempty,gte=0"`
	TemperaturaServicioC float64 `json:"temperatura_servicio_c"`
	Observaciones        string  `json:"observaciones"`
}

// --- Salida ---

// RegistroAlimentacion es un pedido de raciones ya resuelto con sus nombres.
//
// La clave JSON "departamento" se conserva por compatibilidad con la app
// Flutter: la interfaz lo rotula como "Área", la base de datos y el código Go
// lo llaman departamento.
type RegistroAlimentacion struct {
	ID                string `json:"id"`
	Departamento      string `json:"departamento"`
	Supervisor        string `json:"supervisor"`
	Fecha             string `json:"fecha"`
	TipoComida        string `json:"tipo_comida"`
	CantidadRaciones  int    `json:"cantidad_raciones"`
	IncluyeSupervisor bool   `json:"incluye_supervisor"`
	Estado            string `json:"estado"`
	Observaciones     string `json:"observaciones"`

	// Hora de registro (HH:MM). El comprobante que ve el supervisor la
	// muestra para que pueda situar el pedido dentro de la jornada.
	CreadoEn string `json:"creado_en"`
}

// TotalPorComida es el número que la cocina necesita para producir.
type TotalPorComida struct {
	TipoComida string `json:"tipo_comida"`
	APreparar  int    `json:"a_preparar"`  // APROBADO + ENTREGADO
	PorAprobar int    `json:"por_aprobar"` // PENDIENTE: aún puede sumarse
	Entregadas int    `json:"entregadas"`
	Areas      int    `json:"areas"`
}

// DetalleArea desglosa el consolidado para que la cocina sepa el origen.
type DetalleArea struct {
	ID               string `json:"id"`
	Departamento     string `json:"departamento"`
	TipoComida       string `json:"tipo_comida"`
	CantidadRaciones int    `json:"cantidad_raciones"`
	Estado           string `json:"estado"`
	Observaciones    string `json:"observaciones"`
}

// ConsolidadoDia es la respuesta completa del tablero de cocina.
type ConsolidadoDia struct {
	Fecha                 string           `json:"fecha"`
	Totales               []TotalPorComida `json:"totales"`
	DetallePorArea        []DetalleArea    `json:"detalle_por_area"`
	TotalGeneralAPreparar int              `json:"total_general_a_preparar"`
}

// Departamento es un área de la empresa.
type Departamento struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
}
