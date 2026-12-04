package main

import (
	"fmt"
	"net/http"

	"fitmarket/carrito"
	"fitmarket/suplementos"
)

type solicitudItem struct {
	Codigo   string `json:"codigo"`
	Cantidad int    `json:"cantidad"`
}

// carritoDe devuelve el carrito del usuario; si aún no tiene uno, lo crea.
// Antes comprueba que la cédula pertenezca a un usuario registrado.
func (s *Servidor) carritoDe(cedula string) (*carrito.Carrito, error) {
	u, err := s.registro.ConsultarUsuario(cedula)
	if err != nil {
		return nil, err
	}
	if c, existe := s.carritos[u.Cedula()]; existe {
		return c, nil
	}
	c, err := carrito.NuevoCarrito(u)
	if err != nil {
		return nil, err
	}
	s.carritos[u.Cedula()] = c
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
//
// El código puede ser de un artículo o de un suplemento: productoVendible lo
// busca en los dos y el carrito lo recibe como Vendible (polimorfismo).
func (s *Servidor) agregarAlCarrito(w http.ResponseWriter, r *http.Request) {
	c, err := s.carritoDe(r.PathValue("cedula"))
	if err != nil {
		escribirError(w, err)
		return
	}
	var d solicitudItem
	if err := leerJSON(r, &d); err != nil {
		escribirError(w, err)
		return
	}
	p, err := s.productoVendible(d.Codigo)
	if err != nil {
		escribirError(w, err)
		return
	}
	// Aserción de tipo: si el Vendible es en realidad un Suplemento vencido,
	// se informa ese motivo concreto en lugar de un genérico "sin disponibilidad".
	if sup, esSuplemento := p.(*suplementos.Suplemento); esSuplemento && sup.EstaVencido() {
		escribirError(w, fmt.Errorf("%w: %s", suplementos.ErrVencido, sup.Nombre()))
		return
	}
	if err := c.AgregarAlCarrito(p, d.Cantidad); err != nil {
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
