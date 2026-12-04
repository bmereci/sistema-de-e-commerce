package main

import (
	"net/http"

	"fitmarket/soporte"
)

type solicitudTicket struct {
	Tipo    string `json:"tipo"`
	Mensaje string `json:"mensaje"`
}

type solicitudRespuesta struct {
	Respuesta string `json:"respuesta"`
}

// listaTickets convierte una lista de tickets a JSON.
func listaTickets(tickets []*soporte.Ticket) []ticketJSON {
	lista := []ticketJSON{}
	for _, t := range tickets {
		lista = append(lista, aTicketJSON(t))
	}
	return lista
}

// crearTicket — POST /api/usuarios/{cedula}/tickets  {"tipo":"sugerencia","mensaje":"..."}
func (s *Servidor) crearTicket(w http.ResponseWriter, r *http.Request) {
	u, err := s.registro.ConsultarUsuario(r.PathValue("cedula"))
	if err != nil {
		escribirError(w, err)
		return
	}
	var d solicitudTicket
	if err := leerJSON(r, &d); err != nil {
		escribirError(w, err)
		return
	}
	t, err := s.mesa.CrearTicket(u, d.Tipo, d.Mensaje)
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusCreated, aTicketJSON(t))
}

// ticketsDeUsuario — GET /api/usuarios/{cedula}/tickets
func (s *Servidor) ticketsDeUsuario(w http.ResponseWriter, r *http.Request) {
	u, err := s.registro.ConsultarUsuario(r.PathValue("cedula"))
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, listaTickets(s.mesa.TicketsDeUsuario(u.Cedula())))
}

// listarPorEstado — GET /api/tickets?estado=abierto (uso de la administración)
// Sin el parámetro estado devuelve todos los tickets.
func (s *Servidor) listarPorEstado(w http.ResponseWriter, r *http.Request) {
	tickets, err := s.mesa.ListarPorEstado(r.URL.Query().Get("estado"))
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, listaTickets(tickets))
}

// consultarTicket — GET /api/tickets/{id}
func (s *Servidor) consultarTicket(w http.ResponseWriter, r *http.Request) {
	t, err := s.mesa.ConsultarTicket(r.PathValue("id"))
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, aTicketJSON(t))
}

// responderTicket — PUT /api/tickets/{id}/respuesta  {"respuesta":"..."} (uso de la administración)
func (s *Servidor) responderTicket(w http.ResponseWriter, r *http.Request) {
	var d solicitudRespuesta
	if err := leerJSON(r, &d); err != nil {
		escribirError(w, err)
		return
	}
	t, err := s.mesa.ResponderTicket(r.PathValue("id"), d.Respuesta)
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, aTicketJSON(t))
}

// cerrarTicket — PUT /api/tickets/{id}/cerrar
func (s *Servidor) cerrarTicket(w http.ResponseWriter, r *http.Request) {
	t, err := s.mesa.CerrarTicket(r.PathValue("id"))
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, aTicketJSON(t))
}
