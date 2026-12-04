package main

import (
	"net/http"
)

// metodosPago — GET /api/pagos/metodos
func (s *Servidor) metodosPago(w http.ResponseWriter, r *http.Request) {
	escribirJSON(w, http.StatusOK, s.procesador.MetodosAceptados())
}

// consultarPago — GET /api/pagos/{id}
func (s *Servidor) consultarPago(w http.ResponseWriter, r *http.Request) {
	p, err := s.procesador.ConsultarPago(r.PathValue("id"))
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, aPagoJSON(p))
}

// pagosDeUsuario — GET /api/usuarios/{cedula}/pagos
// Incluye compras y membresías, con su estado (cobrado o reembolsado).
func (s *Servidor) pagosDeUsuario(w http.ResponseWriter, r *http.Request) {
	u, err := s.registro.ConsultarUsuario(r.PathValue("cedula"))
	if err != nil {
		escribirError(w, err)
		return
	}
	lista := []pagoJSON{}
	for _, p := range s.procesador.PagosDeUsuario(u.Cedula()) {
		lista = append(lista, aPagoJSON(p))
	}
	escribirJSON(w, http.StatusOK, lista)
}
