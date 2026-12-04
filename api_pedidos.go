package main

import (
	"net/http"
)

type solicitudPedido struct {
	MetodoPago string `json:"metodo_pago"`
}

type solicitudEstado struct {
	Estado string `json:"estado"`
}

// confirmarPedido — POST /api/usuarios/{cedula}/pedidos  {"metodo_pago":"tarjeta"}
//
// GestorPedidos.ConfirmarPedido valida el stock, aplica el 10 % de descuento
// si el cliente es socio activo, cobra con el paquete pagos, descuenta el
// inventario y vacía el carrito.
func (s *Servidor) confirmarPedido(w http.ResponseWriter, r *http.Request) {
	c, err := s.carritoDe(r.PathValue("cedula"))
	if err != nil {
		escribirError(w, err)
		return
	}
	var d solicitudPedido
	if err := leerJSON(r, &d); err != nil {
		escribirError(w, err)
		return
	}
	p, err := s.pedidos.ConfirmarPedido(c, d.MetodoPago)
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusCreated, aPedidoJSON(p))
}

// historialPedidos — GET /api/usuarios/{cedula}/pedidos
func (s *Servidor) historialPedidos(w http.ResponseWriter, r *http.Request) {
	u, err := s.registro.ConsultarUsuario(r.PathValue("cedula"))
	if err != nil {
		escribirError(w, err)
		return
	}
	lista := []pedidoJSON{}
	for _, p := range s.pedidos.HistorialPedidos(u.Cedula()) {
		lista = append(lista, aPedidoJSON(p))
	}
	escribirJSON(w, http.StatusOK, lista)
}

// consultarPedido — GET /api/pedidos/{id}
func (s *Servidor) consultarPedido(w http.ResponseWriter, r *http.Request) {
	p, err := s.pedidos.ConsultarPedido(r.PathValue("id"))
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, aPedidoJSON(p))
}

// actualizarEstado — PUT /api/pedidos/{id}/estado  {"estado":"enviado"} (uso de la administración)
// El setter SetEstado solo permite avanzar: pagado → enviado → entregado.
func (s *Servidor) actualizarEstado(w http.ResponseWriter, r *http.Request) {
	var d solicitudEstado
	if err := leerJSON(r, &d); err != nil {
		escribirError(w, err)
		return
	}
	p, err := s.pedidos.ActualizarEstado(r.PathValue("id"), d.Estado)
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, aPedidoJSON(p))
}

// cancelarPedido — DELETE /api/pedidos/{id}
// Solo para pedidos que aún no se envían: reembolsa el pago y repone el stock.
func (s *Servidor) cancelarPedido(w http.ResponseWriter, r *http.Request) {
	p, err := s.pedidos.CancelarPedido(r.PathValue("id"))
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, aPedidoJSON(p))
}
