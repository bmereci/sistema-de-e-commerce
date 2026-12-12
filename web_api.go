package main

// =====================================================================
// SERVICIOS REST (manejadores HTTP)
// =====================================================================
//
// Cada función de este archivo atiende una ruta. El patrón es siempre:
//  1. Leer los datos de la ruta ({cedula}, {codigo}...) o del cuerpo JSON.
//  2. Llamar al método de la clase que corresponde (los mismos que usa la terminal).
//  3. Si hay error, responder con escribirError (elige el código HTTP).
//  4. Si todo va bien, responder con escribirJSON y el objeto convertido a DTO.
//
// Las reglas del negocio NO están aquí: viven en los 8 paquetes.

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"sistema-de-e-commerce/carrito"
	"sistema-de-e-commerce/catalogo"
	"sistema-de-e-commerce/suplementos"
	"sistema-de-e-commerce/suscripciones"
)

// =====================================================================
// Usuarios
// =====================================================================

type solicitudRegistro struct {
	Cedula string `json:"cedula"`
	Nombre string `json:"nombre"`
	Correo string `json:"correo"`
	Clave  string `json:"clave"`
}

// registrarUsuario — POST /api/usuarios
func (s *Servidor) registrarUsuario(w http.ResponseWriter, r *http.Request) {
	var datos solicitudRegistro
	if err := leerJSON(r, &datos); err != nil {
		escribirError(w, err)
		return
	}
	nuevo, err := s.app.registro.RegistrarUsuario(datos.Cedula, datos.Nombre, datos.Correo, datos.Clave)
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusCreated, aUsuarioJSON(nuevo))
}

// iniciarSesion — POST /api/login  {"correo":"...","clave":"..."}
func (s *Servidor) iniciarSesion(w http.ResponseWriter, r *http.Request) {
	var datos struct {
		Correo string `json:"correo"`
		Clave  string `json:"clave"`
	}
	if err := leerJSON(r, &datos); err != nil {
		escribirError(w, err)
		return
	}
	u, err := s.app.registro.IniciarSesion(datos.Correo, datos.Clave)
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, aUsuarioJSON(u))
}

// consultarUsuario — GET /api/usuarios/{cedula}
func (s *Servidor) consultarUsuario(w http.ResponseWriter, r *http.Request) {
	u, err := s.app.registro.BuscarUsuario(r.PathValue("cedula"))
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, aUsuarioJSON(u))
}

// actualizarCorreo — PUT /api/usuarios/{cedula}/correo  {"correo":"nuevo@correo.com"}
func (s *Servidor) actualizarCorreo(w http.ResponseWriter, r *http.Request) {
	var datos struct {
		Correo string `json:"correo"`
	}
	if err := leerJSON(r, &datos); err != nil {
		escribirError(w, err)
		return
	}
	cedula := r.PathValue("cedula")
	if err := s.app.registro.ActualizarCorreo(cedula, datos.Correo); err != nil {
		escribirError(w, err)
		return
	}
	u, err := s.app.registro.BuscarUsuario(cedula)
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, aUsuarioJSON(u))
}

// =====================================================================
// Catálogo y suplementos
// =====================================================================

// listarArticulos — GET /api/articulos?categoria=ropa&precio_max=20
// Los dos filtros son opcionales y se combinan en un solo criterio que
// se pasa a Catalogo.FiltrarProductos (función de orden superior).
func (s *Servidor) listarArticulos(w http.ResponseWriter, r *http.Request) {
	categoria := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("categoria")))
	precioMax := 0.0
	if texto := r.URL.Query().Get("precio_max"); texto != "" {
		valor, err := strconv.ParseFloat(texto, 64)
		if err != nil || valor <= 0 {
			escribirError(w, fmt.Errorf("%w: precio_max=%q", errParametro, texto))
			return
		}
		precioMax = valor
	}
	lista := s.app.catalogo.FiltrarProductos(func(a *catalogo.Articulo) bool {
		return (categoria == "" || a.Categoria() == categoria) && (precioMax == 0 || a.Precio() <= precioMax)
	})
	respuesta := []articuloJSON{}
	for _, a := range lista {
		respuesta = append(respuesta, aArticuloJSON(a))
	}
	escribirJSON(w, http.StatusOK, respuesta)
}

// consultarArticulo — GET /api/articulos/{codigo}
func (s *Servidor) consultarArticulo(w http.ResponseWriter, r *http.Request) {
	a, err := s.app.catalogo.BuscarProducto(r.PathValue("codigo"))
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, aArticuloJSON(a))
}

// listarSuplementos — GET /api/suplementos?tipo=proteina (tipo es opcional)
func (s *Servidor) listarSuplementos(w http.ResponseWriter, r *http.Request) {
	lista := s.app.inventario.ListarSuplementos()
	if tipo := r.URL.Query().Get("tipo"); tipo != "" {
		lista = s.app.inventario.ListarPorTipo(tipo)
	}
	respuesta := []suplementoJSON{}
	for _, sup := range lista {
		respuesta = append(respuesta, aSuplementoJSON(sup))
	}
	escribirJSON(w, http.StatusOK, respuesta)
}

// consultarSuplemento — GET /api/suplementos/{codigo}
func (s *Servidor) consultarSuplemento(w http.ResponseWriter, r *http.Request) {
	sup, err := s.app.inventario.BuscarSuplemento(r.PathValue("codigo"))
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, aSuplementoJSON(sup))
}

// =====================================================================
// Carrito
// =====================================================================

// carritoDe devuelve el carrito del cliente; si no tiene uno, lo crea.
// Primero comprueba que la cédula sea de un cliente registrado.
func (s *Servidor) carritoDe(cedula string) (*carrito.Carrito, error) {
	u, err := s.app.registro.BuscarUsuario(cedula)
	if err != nil {
		return nil, err
	}
	if c, existe := s.app.carritos[u.Cedula()]; existe {
		return c, nil
	}
	c, err := carrito.NuevoCarrito(u.Cedula())
	if err != nil {
		return nil, err
	}
	s.app.carritos[u.Cedula()] = c
	return c, nil
}

// verCarrito — GET /api/usuarios/{cedula}/carrito
func (s *Servidor) verCarrito(w http.ResponseWriter, r *http.Request) {
	c, err := s.carritoDe(r.PathValue("cedula"))
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, aCarritoJSON(c))
}

// agregarAlCarrito — POST /api/usuarios/{cedula}/carrito  {"codigo":"R001","cantidad":2}
func (s *Servidor) agregarAlCarrito(w http.ResponseWriter, r *http.Request) {
	c, err := s.carritoDe(r.PathValue("cedula"))
	if err != nil {
		escribirError(w, err)
		return
	}
	var datos struct {
		Codigo   string `json:"codigo"`
		Cantidad int    `json:"cantidad"`
	}
	if err := leerJSON(r, &datos); err != nil {
		escribirError(w, err)
		return
	}
	producto, err := s.app.buscarVendible(datos.Codigo)
	if err != nil {
		escribirError(w, fmt.Errorf("%w: %s", errNoEncontrado, datos.Codigo))
		return
	}
	// Aserción de tipo: un suplemento vencido recibe un mensaje concreto.
	if sup, esSuplemento := producto.(*suplementos.Suplemento); esSuplemento && sup.EstaVencido() {
		escribirError(w, fmt.Errorf("%w: %s", suplementos.ErrVencido, sup.Nombre()))
		return
	}
	if err := c.AgregarAlCarrito(producto, datos.Cantidad); err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, aCarritoJSON(c))
}

// quitarDelCarrito — DELETE /api/usuarios/{cedula}/carrito/{codigo}
func (s *Servidor) quitarDelCarrito(w http.ResponseWriter, r *http.Request) {
	c, err := s.carritoDe(r.PathValue("cedula"))
	if err != nil {
		escribirError(w, err)
		return
	}
	if err := c.QuitarDelCarrito(r.PathValue("codigo")); err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, aCarritoJSON(c))
}

// =====================================================================
// Pedidos y pagos
// =====================================================================

// confirmarPedido — POST /api/usuarios/{cedula}/pedidos
// Cuerpo: {"metodo_pago": {"tipo":"tarjeta","numero":"...","titular":"..."}}
// Si el cliente es socio activo se aplica el 10 % de descuento.
func (s *Servidor) confirmarPedido(w http.ResponseWriter, r *http.Request) {
	c, err := s.carritoDe(r.PathValue("cedula"))
	if err != nil {
		escribirError(w, err)
		return
	}
	var datos struct {
		MetodoPago metodoPagoJSON `json:"metodo_pago"`
	}
	if err := leerJSON(r, &datos); err != nil {
		escribirError(w, err)
		return
	}
	metodo, err := datos.MetodoPago.aMetodoPago()
	if err != nil {
		escribirError(w, err)
		return
	}
	esSocio := s.app.membresias.EsSocioActivo(c.Cedula())
	pedido, err := s.app.pedidos.ConfirmarPedido(c, metodo, esSocio)
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusCreated, aPedidoJSON(pedido))
}

// historialPedidos — GET /api/usuarios/{cedula}/pedidos
func (s *Servidor) historialPedidos(w http.ResponseWriter, r *http.Request) {
	u, err := s.app.registro.BuscarUsuario(r.PathValue("cedula"))
	if err != nil {
		escribirError(w, err)
		return
	}
	respuesta := []pedidoJSON{}
	for _, p := range s.app.pedidos.HistorialPedidos(u.Cedula()) {
		respuesta = append(respuesta, aPedidoJSON(p))
	}
	escribirJSON(w, http.StatusOK, respuesta)
}

// cancelarPedido — DELETE /api/usuarios/{cedula}/pedidos/{id}
// Antes de cancelar se verifica que el pedido sea del cliente.
func (s *Servidor) cancelarPedido(w http.ResponseWriter, r *http.Request) {
	pedido, err := s.app.pedidos.BuscarPedido(r.PathValue("id"))
	if err != nil {
		escribirError(w, err)
		return
	}
	if pedido.Cedula() != r.PathValue("cedula") {
		escribirError(w, errPedidoAjeno)
		return
	}
	cancelado, err := s.app.pedidos.CancelarPedido(pedido.ID())
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, aPedidoJSON(cancelado))
}

// pagosDeUsuario — GET /api/usuarios/{cedula}/pagos
func (s *Servidor) pagosDeUsuario(w http.ResponseWriter, r *http.Request) {
	u, err := s.app.registro.BuscarUsuario(r.PathValue("cedula"))
	if err != nil {
		escribirError(w, err)
		return
	}
	respuesta := []pagoJSON{}
	for _, p := range s.app.caja.PagosDeUsuario(u.Cedula()) {
		respuesta = append(respuesta, aPagoJSON(p))
	}
	escribirJSON(w, http.StatusOK, respuesta)
}

// =====================================================================
// Suscripciones
// =====================================================================

// planesDisponibles — GET /api/planes
// Recorre los planes como la interfaz Plan: cada uno informa nombre, precio y duración.
func (s *Servidor) planesDisponibles(w http.ResponseWriter, r *http.Request) {
	respuesta := []planJSON{}
	for _, p := range suscripciones.PlanesDisponibles() {
		respuesta = append(respuesta, aPlanJSON(p))
	}
	escribirJSON(w, http.StatusOK, respuesta)
}

// consultarSuscripcion — GET /api/usuarios/{cedula}/suscripcion
func (s *Servidor) consultarSuscripcion(w http.ResponseWriter, r *http.Request) {
	sus, err := s.app.membresias.BuscarSuscripcion(r.PathValue("cedula"))
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, aSuscripcionJSON(sus))
}

// suscribir — POST /api/usuarios/{cedula}/suscripcion
// Cuerpo: {"plan":"mensual","metodo_pago":{"tipo":"efectivo"}}
func (s *Servidor) suscribir(w http.ResponseWriter, r *http.Request) {
	u, err := s.app.registro.BuscarUsuario(r.PathValue("cedula"))
	if err != nil {
		escribirError(w, err)
		return
	}
	var datos struct {
		Plan       string         `json:"plan"`
		MetodoPago metodoPagoJSON `json:"metodo_pago"`
	}
	if err := leerJSON(r, &datos); err != nil {
		escribirError(w, err)
		return
	}
	plan, err := suscripciones.PlanPorNombre(datos.Plan)
	if err != nil {
		escribirError(w, err)
		return
	}
	metodo, err := datos.MetodoPago.aMetodoPago()
	if err != nil {
		escribirError(w, err)
		return
	}
	sus, pago, err := s.app.membresias.Suscribir(u.Cedula(), plan, metodo)
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusCreated, operacionConPagoJSON{Suscripcion: aSuscripcionJSON(sus), Pago: aPagoJSON(pago)})
}

// renovarSuscripcion — POST /api/usuarios/{cedula}/suscripcion/renovar  {"metodo_pago":{...}}
func (s *Servidor) renovarSuscripcion(w http.ResponseWriter, r *http.Request) {
	var datos struct {
		MetodoPago metodoPagoJSON `json:"metodo_pago"`
	}
	if err := leerJSON(r, &datos); err != nil {
		escribirError(w, err)
		return
	}
	metodo, err := datos.MetodoPago.aMetodoPago()
	if err != nil {
		escribirError(w, err)
		return
	}
	cedula := r.PathValue("cedula")
	pago, err := s.app.membresias.RenovarSuscripcion(cedula, metodo)
	if err != nil {
		escribirError(w, err)
		return
	}
	sus, err := s.app.membresias.BuscarSuscripcion(cedula)
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, operacionConPagoJSON{Suscripcion: aSuscripcionJSON(sus), Pago: aPagoJSON(pago)})
}

// cambiarPlan — PUT /api/usuarios/{cedula}/suscripcion/plan  {"plan":"anual"}
func (s *Servidor) cambiarPlan(w http.ResponseWriter, r *http.Request) {
	var datos struct {
		Plan string `json:"plan"`
	}
	if err := leerJSON(r, &datos); err != nil {
		escribirError(w, err)
		return
	}
	plan, err := suscripciones.PlanPorNombre(datos.Plan)
	if err != nil {
		escribirError(w, err)
		return
	}
	cedula := r.PathValue("cedula")
	if err := s.app.membresias.CambiarPlan(cedula, plan); err != nil {
		escribirError(w, err)
		return
	}
	sus, err := s.app.membresias.BuscarSuscripcion(cedula)
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, aSuscripcionJSON(sus))
}

// cancelarSuscripcion — DELETE /api/usuarios/{cedula}/suscripcion
func (s *Servidor) cancelarSuscripcion(w http.ResponseWriter, r *http.Request) {
	cedula := r.PathValue("cedula")
	if err := s.app.membresias.CancelarSuscripcion(cedula); err != nil {
		escribirError(w, err)
		return
	}
	sus, err := s.app.membresias.BuscarSuscripcion(cedula)
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, aSuscripcionJSON(sus))
}

// =====================================================================
// Soporte (cliente)
// =====================================================================

// crearTicket — POST /api/usuarios/{cedula}/tickets  {"tipo":"sugerencia","mensaje":"..."}
func (s *Servidor) crearTicket(w http.ResponseWriter, r *http.Request) {
	u, err := s.app.registro.BuscarUsuario(r.PathValue("cedula"))
	if err != nil {
		escribirError(w, err)
		return
	}
	var datos struct {
		Tipo    string `json:"tipo"`
		Mensaje string `json:"mensaje"`
	}
	if err := leerJSON(r, &datos); err != nil {
		escribirError(w, err)
		return
	}
	t, err := s.app.mesa.CrearTicket(u.Cedula(), datos.Tipo, datos.Mensaje)
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusCreated, aTicketJSON(t))
}

// ticketsDeUsuario — GET /api/usuarios/{cedula}/tickets
func (s *Servidor) ticketsDeUsuario(w http.ResponseWriter, r *http.Request) {
	u, err := s.app.registro.BuscarUsuario(r.PathValue("cedula"))
	if err != nil {
		escribirError(w, err)
		return
	}
	respuesta := []ticketJSON{}
	for _, t := range s.app.mesa.TicketsDeUsuario(u.Cedula()) {
		respuesta = append(respuesta, aTicketJSON(t))
	}
	escribirJSON(w, http.StatusOK, respuesta)
}

// =====================================================================
// Administración (requieren la cabecera X-Clave-Admin)
// =====================================================================

// agregarArticulo — POST /api/admin/articulos
func (s *Servidor) agregarArticulo(w http.ResponseWriter, r *http.Request) {
	var d struct {
		Codigo    string  `json:"codigo"`
		Nombre    string  `json:"nombre"`
		Categoria string  `json:"categoria"`
		Precio    float64 `json:"precio"`
		Stock     int     `json:"stock"`
	}
	if err := leerJSON(r, &d); err != nil {
		escribirError(w, err)
		return
	}
	a, err := s.app.catalogo.AgregarProducto(d.Codigo, d.Nombre, d.Categoria, d.Precio, d.Stock)
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusCreated, aArticuloJSON(a))
}

// actualizarPrecio — PUT /api/admin/articulos/{codigo}/precio  {"precio":20}
func (s *Servidor) actualizarPrecio(w http.ResponseWriter, r *http.Request) {
	var d struct {
		Precio float64 `json:"precio"`
	}
	if err := leerJSON(r, &d); err != nil {
		escribirError(w, err)
		return
	}
	codigo := r.PathValue("codigo")
	if err := s.app.catalogo.ActualizarPrecio(codigo, d.Precio); err != nil {
		escribirError(w, err)
		return
	}
	a, err := s.app.catalogo.BuscarProducto(codigo)
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, aArticuloJSON(a))
}

// reponerStock — POST /api/admin/articulos/{codigo}/reponer  {"cantidad":5}
// Suma unidades a un artículo (útil para repetir la demostración de concurrencia).
func (s *Servidor) reponerStock(w http.ResponseWriter, r *http.Request) {
	var d struct {
		Cantidad int `json:"cantidad"`
	}
	if err := leerJSON(r, &d); err != nil {
		escribirError(w, err)
		return
	}
	a, err := s.app.catalogo.BuscarProducto(r.PathValue("codigo"))
	if err != nil {
		escribirError(w, err)
		return
	}
	if err := a.ReponerStock(d.Cantidad); err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, aArticuloJSON(a))
}

// agregarSuplemento — POST /api/admin/suplementos
func (s *Servidor) agregarSuplemento(w http.ResponseWriter, r *http.Request) {
	var d struct {
		Codigo string  `json:"codigo"`
		Nombre string  `json:"nombre"`
		Tipo   string  `json:"tipo"`
		Sabor  string  `json:"sabor"`
		Precio float64 `json:"precio"`
		Stock  int     `json:"stock"`
		Vence  string  `json:"vence"`
	}
	if err := leerJSON(r, &d); err != nil {
		escribirError(w, err)
		return
	}
	sup, err := s.app.inventario.AgregarSuplemento(d.Codigo, d.Nombre, d.Tipo, d.Sabor, d.Precio, d.Stock, d.Vence)
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusCreated, aSuplementoJSON(sup))
}

// proximosAVencer — GET /api/admin/suplementos/por-vencer?dias=60
func (s *Servidor) proximosAVencer(w http.ResponseWriter, r *http.Request) {
	dias := 60
	if texto := r.URL.Query().Get("dias"); texto != "" {
		valor, err := strconv.Atoi(texto)
		if err != nil || valor < 0 {
			escribirError(w, fmt.Errorf("%w: dias=%q", errParametro, texto))
			return
		}
		dias = valor
	}
	respuesta := []suplementoJSON{}
	for _, sup := range s.app.inventario.ProximosAVencer(dias) {
		respuesta = append(respuesta, aSuplementoJSON(sup))
	}
	escribirJSON(w, http.StatusOK, respuesta)
}

// listarPedidos — GET /api/admin/pedidos
func (s *Servidor) listarPedidos(w http.ResponseWriter, r *http.Request) {
	respuesta := []pedidoJSON{}
	for _, p := range s.app.pedidos.ListarPedidos() {
		respuesta = append(respuesta, aPedidoJSON(p))
	}
	escribirJSON(w, http.StatusOK, respuesta)
}

// actualizarEstado — PUT /api/admin/pedidos/{id}/estado  {"estado":"enviado"}
func (s *Servidor) actualizarEstado(w http.ResponseWriter, r *http.Request) {
	var d struct {
		Estado string `json:"estado"`
	}
	if err := leerJSON(r, &d); err != nil {
		escribirError(w, err)
		return
	}
	id := r.PathValue("id")
	if err := s.app.pedidos.ActualizarEstado(id, d.Estado); err != nil {
		escribirError(w, err)
		return
	}
	p, err := s.app.pedidos.BuscarPedido(id)
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, aPedidoJSON(p))
}

// listarTickets — GET /api/admin/tickets?estado=abierto (estado es opcional)
func (s *Servidor) listarTickets(w http.ResponseWriter, r *http.Request) {
	lista, err := s.app.mesa.ListarPorEstado(r.URL.Query().Get("estado"))
	if err != nil {
		escribirError(w, err)
		return
	}
	respuesta := []ticketJSON{}
	for _, t := range lista {
		respuesta = append(respuesta, aTicketJSON(t))
	}
	escribirJSON(w, http.StatusOK, respuesta)
}

// responderTicket — PUT /api/admin/tickets/{id}/respuesta  {"respuesta":"..."}
func (s *Servidor) responderTicket(w http.ResponseWriter, r *http.Request) {
	var d struct {
		Respuesta string `json:"respuesta"`
	}
	if err := leerJSON(r, &d); err != nil {
		escribirError(w, err)
		return
	}
	id := r.PathValue("id")
	if err := s.app.mesa.ResponderTicket(id, d.Respuesta); err != nil {
		escribirError(w, err)
		return
	}
	t, err := s.app.mesa.BuscarTicket(id)
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, aTicketJSON(t))
}

// cerrarTicket — PUT /api/admin/tickets/{id}/cerrar
func (s *Servidor) cerrarTicket(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.app.mesa.CerrarTicket(id); err != nil {
		escribirError(w, err)
		return
	}
	t, err := s.app.mesa.BuscarTicket(id)
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, aTicketJSON(t))
}
