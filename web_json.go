package main

// =====================================================================
// SERIALIZACIÓN JSON Y TRADUCCIÓN DE ERRORES A HTTP
// =====================================================================
//
// Serializar es convertir un objeto de Go en texto JSON (json.Marshal o
// json.NewEncoder) y deserializar es el proceso inverso (json.Unmarshal).
//
// Las clases del sistema tienen sus campos privados (encapsulación) y el
// paquete encoding/json solo puede leer campos públicos. Por eso aquí se
// definen estructuras de transferencia (DTO) con campos públicos y
// etiquetas `json:"nombre"`, que se llenan usando los getters de cada clase.

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"

	"sistema-de-e-commerce/carrito"
	"sistema-de-e-commerce/catalogo"
	"sistema-de-e-commerce/pagos"
	"sistema-de-e-commerce/pedidos"
	"sistema-de-e-commerce/soporte"
	"sistema-de-e-commerce/suplementos"
	"sistema-de-e-commerce/suscripciones"
	"sistema-de-e-commerce/usuarios"
)

// Errores propios de la capa web.
var (
	errJSONInvalido  = errors.New("el cuerpo de la solicitud no es un JSON válido")
	errParametro     = errors.New("parámetro no válido")
	errNoAutorizado  = errors.New("se requiere la clave de administración (cabecera X-Clave-Admin)")
	errRutaNoExiste  = errors.New("el servicio solicitado no existe")
	errNoEncontrado  = errors.New("no existe un producto con ese código")
	errMetodoPago    = errors.New("método de pago no válido (tarjeta, transferencia, efectivo)")
	errPedidoAjeno   = errors.New("ese pedido no pertenece al cliente")
	tamanoMaximoJSON = int64(1 << 20) // 1 MB: evita que una petición enorme agote la memoria
)

// ---------------------------------------------------------------------
// Escritura y lectura de JSON
// ---------------------------------------------------------------------

// escribirJSON serializa un valor a JSON y lo envía con el código HTTP indicado.
// json.Marshal convierte el objeto en bytes; si falla, se responde 500.
func escribirJSON(w http.ResponseWriter, estado int, valor any) {
	datos, err := json.Marshal(valor)
	if err != nil {
		log.Println("no se pudo serializar la respuesta:", err)
		http.Error(w, `{"error":"error interno"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(estado)
	if _, err := w.Write(datos); err != nil {
		log.Println("no se pudo enviar la respuesta:", err)
	}
}

// respuestaError es el formato JSON de todos los errores: {"error": "mensaje"}.
type respuestaError struct {
	Error string `json:"error"`
}

// escribirError envía un error como JSON con el código HTTP que le corresponde.
func escribirError(w http.ResponseWriter, err error) {
	escribirJSON(w, estadoHTTP(err), respuestaError{Error: err.Error()})
}

// leerJSON lee el cuerpo de la petición y lo deserializa en destino con
// json.Unmarshal. Se limita el tamaño del cuerpo para proteger el servidor.
func leerJSON(r *http.Request, destino any) error {
	cuerpo, err := io.ReadAll(io.LimitReader(r.Body, tamanoMaximoJSON))
	if err != nil {
		return fmt.Errorf("%w: %v", errJSONInvalido, err)
	}
	if err := json.Unmarshal(cuerpo, destino); err != nil {
		return fmt.Errorf("%w: %v", errJSONInvalido, err)
	}
	return nil
}

// ---------------------------------------------------------------------
// Errores → códigos HTTP
// ---------------------------------------------------------------------

// Grupos de errores de los paquetes según el código HTTP que les corresponde.
var (
	// 404: el recurso no existe.
	erroresNoEncontrado = []error{
		usuarios.ErrUsuarioNoEncontrado, catalogo.ErrArticuloNoEncontrado, suplementos.ErrSuplementoNoEncontrado,
		carrito.ErrProductoNoEnCarrito, pagos.ErrPagoNoEncontrado, pedidos.ErrPedidoNoEncontrado,
		suscripciones.ErrSinSuscripcion, soporte.ErrTicketNoEncontrado, errNoEncontrado, errRutaNoExiste,
	}
	// 409: la petición es válida pero choca con el estado actual de los datos.
	erroresConflicto = []error{
		usuarios.ErrUsuarioExiste, usuarios.ErrCorreoRegistrado, catalogo.ErrArticuloExiste,
		suplementos.ErrSuplementoExiste, suplementos.ErrVencido, carrito.ErrSinDisponibilidad, carrito.ErrCarritoVacio,
		pagos.ErrPagoYaReembolsado, pedidos.ErrTransicionInvalida, pedidos.ErrNoCancelable,
		suscripciones.ErrSuscripcionActiva, suscripciones.ErrSuscripcionCancelada, suscripciones.ErrMismoPlan,
		soporte.ErrTicketCerrado,
	}
	// 401: credenciales o clave de administración incorrectas.
	erroresAutenticacion = []error{usuarios.ErrCredenciales, usuarios.ErrClaveIncorrecta, errNoAutorizado}
)

// estadoHTTP decide el código HTTP de un error. errors.Is y errors.As
// reconocen el error aunque venga envuelto con fmt.Errorf("...: %w").
// Todo error que no esté en los grupos es un dato no válido (400).
func estadoHTTP(err error) int {
	var errStock catalogo.ErrorStock
	var errRechazo pagos.ErrorPagoRechazado
	switch {
	case coincide(err, erroresNoEncontrado):
		return http.StatusNotFound
	case coincide(err, erroresConflicto), errors.As(err, &errStock):
		return http.StatusConflict
	case coincide(err, erroresAutenticacion):
		return http.StatusUnauthorized
	case errors.As(err, &errRechazo):
		return http.StatusPaymentRequired // 402: el método de pago rechazó el cobro
	default:
		return http.StatusBadRequest
	}
}

// coincide indica si err es (o envuelve) alguno de los errores de la lista.
func coincide(err error, lista []error) bool {
	for _, objetivo := range lista {
		if errors.Is(err, objetivo) {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------
// Método de pago recibido en JSON
// ---------------------------------------------------------------------

// metodoPagoJSON es lo que envía el cliente para pagar, por ejemplo:
// {"tipo":"tarjeta","numero":"4111111111111111","titular":"Bryan Mereci"}
type metodoPagoJSON struct {
	Tipo       string `json:"tipo"`
	Numero     string `json:"numero,omitempty"`
	Titular    string `json:"titular,omitempty"`
	Banco      string `json:"banco,omitempty"`
	Referencia string `json:"referencia,omitempty"`
}

// aMetodoPago crea el objeto concreto que cumple la interfaz pagos.MetodoPago.
// Es una "fábrica": según el tipo, devuelve una Tarjeta, Transferencia o Efectivo.
func (m metodoPagoJSON) aMetodoPago() (pagos.MetodoPago, error) {
	switch strings.ToLower(strings.TrimSpace(m.Tipo)) {
	case "tarjeta":
		return pagos.NuevaTarjeta(m.Numero, m.Titular)
	case "transferencia":
		return pagos.NuevaTransferencia(m.Banco, m.Referencia)
	case "efectivo":
		return pagos.Efectivo{}, nil
	default:
		return nil, fmt.Errorf("%w: %q", errMetodoPago, m.Tipo)
	}
}

// ---------------------------------------------------------------------
// DTO: cómo se ve cada objeto en JSON
// ---------------------------------------------------------------------

type usuarioJSON struct {
	Cedula string `json:"cedula"`
	Nombre string `json:"nombre"`
	Correo string `json:"correo"`
}

func aUsuarioJSON(u *usuarios.Usuario) usuarioJSON {
	return usuarioJSON{Cedula: u.Cedula(), Nombre: u.Nombre(), Correo: u.Correo()}
}

type articuloJSON struct {
	Codigo    string  `json:"codigo"`
	Nombre    string  `json:"nombre"`
	Categoria string  `json:"categoria"`
	Precio    float64 `json:"precio"`
	Stock     int     `json:"stock"`
}

func aArticuloJSON(a *catalogo.Articulo) articuloJSON {
	return articuloJSON{Codigo: a.Codigo(), Nombre: a.Nombre(), Categoria: a.Categoria(), Precio: a.Precio(), Stock: a.Stock()}
}

type suplementoJSON struct {
	Codigo  string  `json:"codigo"`
	Nombre  string  `json:"nombre"`
	Tipo    string  `json:"tipo"`
	Sabor   string  `json:"sabor"`
	Precio  float64 `json:"precio"`
	Stock   int     `json:"stock"`
	Vence   string  `json:"vence"`
	Vencido bool    `json:"vencido"`
}

func aSuplementoJSON(s *suplementos.Suplemento) suplementoJSON {
	return suplementoJSON{Codigo: s.Codigo(), Nombre: s.Nombre(), Tipo: s.Tipo(), Sabor: s.Sabor(), Precio: s.Precio(),
		Stock: s.Stock(), Vence: s.Vence().Format(suplementos.FormatoFecha), Vencido: s.EstaVencido()}
}

type itemJSON struct {
	Codigo   string  `json:"codigo"`
	Nombre   string  `json:"nombre"`
	Detalle  string  `json:"detalle"`
	Precio   float64 `json:"precio"`
	Cantidad int     `json:"cantidad"`
	Subtotal float64 `json:"subtotal"`
}

type carritoJSON struct {
	Cedula string     `json:"cedula"`
	Items  []itemJSON `json:"items"`
	Total  float64    `json:"total"`
}

// aCarritoJSON recorre las líneas del carrito; cada una guarda un Vendible,
// así que no importa si el producto es un artículo o un suplemento.
func aCarritoJSON(c *carrito.Carrito) carritoJSON {
	resultado := carritoJSON{Cedula: c.Cedula(), Items: []itemJSON{}}
	for _, it := range c.Items() {
		p := it.Producto()
		resultado.Items = append(resultado.Items, itemJSON{Codigo: p.Codigo(), Nombre: p.Nombre(), Detalle: describir(p),
			Precio: p.Precio(), Cantidad: it.Cantidad(), Subtotal: it.Subtotal()})
		resultado.Total += it.Subtotal()
	}
	return resultado
}

type pagoJSON struct {
	ID          string  `json:"id"`
	Concepto    string  `json:"concepto"`
	Monto       float64 `json:"monto"`
	Metodo      string  `json:"metodo"`
	Fecha       string  `json:"fecha"`
	Reembolsado bool    `json:"reembolsado"`
}

func aPagoJSON(p *pagos.Pago) pagoJSON {
	return pagoJSON{ID: p.ID(), Concepto: p.Concepto(), Monto: p.Monto(), Metodo: p.Metodo(),
		Fecha: p.Fecha().Format("2006-01-02 15:04"), Reembolsado: p.Reembolsado()}
}

type lineaJSON struct {
	Codigo   string  `json:"codigo"`
	Nombre   string  `json:"nombre"`
	Precio   float64 `json:"precio"`
	Cantidad int     `json:"cantidad"`
	Subtotal float64 `json:"subtotal"`
}

type pedidoJSON struct {
	ID        string      `json:"id"`
	Cedula    string      `json:"cedula"`
	Fecha     string      `json:"fecha"`
	Estado    string      `json:"estado"`
	Lineas    []lineaJSON `json:"lineas"`
	Subtotal  float64     `json:"subtotal"`
	Descuento float64     `json:"descuento"`
	Total     float64     `json:"total"`
	Pago      pagoJSON    `json:"pago"`
}

func aPedidoJSON(p *pedidos.Pedido) pedidoJSON {
	resultado := pedidoJSON{ID: p.ID(), Cedula: p.Cedula(), Fecha: p.Fecha().Format("2006-01-02 15:04"), Estado: p.Estado(),
		Lineas: []lineaJSON{}, Subtotal: p.Subtotal(), Descuento: p.Descuento(), Total: p.Total(), Pago: aPagoJSON(p.Pago())}
	for _, l := range p.Lineas() {
		resultado.Lineas = append(resultado.Lineas, lineaJSON{Codigo: l.Producto().Codigo(), Nombre: l.Producto().Nombre(),
			Precio: l.PrecioUnitario(), Cantidad: l.Cantidad(), Subtotal: l.Subtotal()})
	}
	return resultado
}

type planJSON struct {
	Nombre        string  `json:"nombre"`
	Precio        float64 `json:"precio"`
	DuracionMeses int     `json:"duracion_meses"`
}

func aPlanJSON(p suscripciones.Plan) planJSON {
	return planJSON{Nombre: p.Nombre(), Precio: p.Precio(), DuracionMeses: p.DuracionMeses()}
}

type suscripcionJSON struct {
	Plan          planJSON `json:"plan"`
	Inicio        string   `json:"inicio"`
	Vence         string   `json:"vence"`
	Estado        string   `json:"estado"`
	DiasRestantes int      `json:"dias_restantes"`
}

func aSuscripcionJSON(s *suscripciones.Suscripcion) suscripcionJSON {
	return suscripcionJSON{Plan: aPlanJSON(s.Plan()), Inicio: s.Inicio().Format("2006-01-02"),
		Vence: s.Vence().Format("2006-01-02"), Estado: s.Estado(), DiasRestantes: s.DiasRestantes()}
}

// operacionConPagoJSON es la respuesta de suscribir y renovar: membresía y comprobante.
type operacionConPagoJSON struct {
	Suscripcion suscripcionJSON `json:"suscripcion"`
	Pago        pagoJSON        `json:"pago"`
}

type ticketJSON struct {
	ID        string `json:"id"`
	Cedula    string `json:"cedula"`
	Tipo      string `json:"tipo"`
	Mensaje   string `json:"mensaje"`
	Estado    string `json:"estado"`
	Respuesta string `json:"respuesta"`
	Fecha     string `json:"fecha"`
}

func aTicketJSON(t *soporte.Ticket) ticketJSON {
	return ticketJSON{ID: t.ID(), Cedula: t.Cedula(), Tipo: t.Tipo(), Mensaje: t.Mensaje(), Estado: t.Estado(),
		Respuesta: t.Respuesta(), Fecha: t.Fecha().Format("2006-01-02 15:04")}
}

type estadisticasJSON struct {
	PeticionesTotales int64 `json:"peticiones_totales"`
	PeticionesEnCurso int64 `json:"peticiones_en_curso"`
	MaximoSimultaneas int64 `json:"maximo_simultaneas"`
	GoroutinesActivas int   `json:"goroutines_activas"`
	NucleosCPU        int   `json:"nucleos_cpu"`
	SegundosEncendido int64 `json:"segundos_encendido"`
}

// mensajeJSON se usa en respuestas que solo informan algo.
type mensajeJSON struct {
	Mensaje string `json:"mensaje"`
}
