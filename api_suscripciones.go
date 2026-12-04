package main

import (
	"net/http"

	"fitmarket/suscripciones"
)

type solicitudSuscripcion struct {
	Plan       string `json:"plan"`
	MetodoPago string `json:"metodo_pago"`
}

type solicitudPlan struct {
	Plan string `json:"plan"`
}

type solicitudRenovacion struct {
	MetodoPago string `json:"metodo_pago"`
}

// planesDisponibles — GET /api/planes
// Recorre los planes como la interfaz Plan: cada uno informa su nombre, precio y duración.
func (s *Servidor) planesDisponibles(w http.ResponseWriter, r *http.Request) {
	planes := []planJSON{}
	for _, p := range suscripciones.PlanesDisponibles() {
		planes = append(planes, aPlanJSON(p))
	}
	escribirJSON(w, http.StatusOK, planes)
}

// suscribir — POST /api/usuarios/{cedula}/suscripcion  {"plan":"mensual","metodo_pago":"tarjeta"}
// Gestor.Suscribir cobra el plan con el paquete pagos y crea la membresía.
// Responde 409 si el usuario ya tiene una suscripción activa (y no cobra).
func (s *Servidor) suscribir(w http.ResponseWriter, r *http.Request) {
	u, err := s.registro.ConsultarUsuario(r.PathValue("cedula"))
	if err != nil {
		escribirError(w, err)
		return
	}
	var d solicitudSuscripcion
	if err := leerJSON(r, &d); err != nil {
		escribirError(w, err)
		return
	}
	plan, err := suscripciones.PlanPorNombre(d.Plan)
	if err != nil {
		escribirError(w, err)
		return
	}
	sus, pago, err := s.membresias.Suscribir(u, plan, d.MetodoPago)
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusCreated, suscripcionConPagoJSON{Suscripcion: aSuscripcionJSON(sus), Pago: aPagoJSON(pago)})
}

// consultarSuscripcion — GET /api/usuarios/{cedula}/suscripcion
func (s *Servidor) consultarSuscripcion(w http.ResponseWriter, r *http.Request) {
	sus, err := s.membresias.ConsultarSuscripcion(r.PathValue("cedula"))
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, aSuscripcionJSON(sus))
}

// cambiarPlan — PUT /api/usuarios/{cedula}/suscripcion/plan  {"plan":"anual"}
// Usa el setter SetPlan, que rechaza el mismo plan o una suscripción cancelada.
func (s *Servidor) cambiarPlan(w http.ResponseWriter, r *http.Request) {
	var d solicitudPlan
	if err := leerJSON(r, &d); err != nil {
		escribirError(w, err)
		return
	}
	plan, err := suscripciones.PlanPorNombre(d.Plan)
	if err != nil {
		escribirError(w, err)
		return
	}
	sus, err := s.membresias.CambiarPlan(r.PathValue("cedula"), plan)
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, aSuscripcionJSON(sus))
}

// renovarSuscripcion — POST /api/usuarios/{cedula}/suscripcion/renovar  {"metodo_pago":"efectivo"}
func (s *Servidor) renovarSuscripcion(w http.ResponseWriter, r *http.Request) {
	var d solicitudRenovacion
	if err := leerJSON(r, &d); err != nil {
		escribirError(w, err)
		return
	}
	cedula := r.PathValue("cedula")
	pago, err := s.membresias.RenovarSuscripcion(cedula, d.MetodoPago)
	if err != nil {
		escribirError(w, err)
		return
	}
	sus, err := s.membresias.ConsultarSuscripcion(cedula)
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, suscripcionConPagoJSON{Suscripcion: aSuscripcionJSON(sus), Pago: aPagoJSON(pago)})
}

// cancelarSuscripcion — DELETE /api/usuarios/{cedula}/suscripcion
func (s *Servidor) cancelarSuscripcion(w http.ResponseWriter, r *http.Request) {
	sus, err := s.membresias.CancelarSuscripcion(r.PathValue("cedula"))
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, aSuscripcionJSON(sus))
}
