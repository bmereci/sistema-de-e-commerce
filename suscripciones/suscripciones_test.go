package suscripciones

// Pruebas unitarias del paquete suscripciones.

import (
	"errors"
	"testing"

	"sistema-de-e-commerce/pagos"
)

func TestPlanesComoInterfaz(t *testing.T) {
	esperado := map[string]struct {
		precio float64
		meses  int
	}{"mensual": {35, 1}, "anual": {350, 12}}
	for _, p := range PlanesDisponibles() { // cada p es de tipo Plan (interfaz)
		e := esperado[p.Nombre()]
		if p.Precio() != e.precio || p.DuracionMeses() != e.meses {
			t.Errorf("plan %s: $%.2f/%d meses", p.Nombre(), p.Precio(), p.DuracionMeses())
		}
	}
	if _, err := PlanPorNombre("semanal"); !errors.Is(err, ErrPlanInvalido) {
		t.Errorf("se esperaba ErrPlanInvalido, llegó %v", err)
	}
}

func TestCicloDeMembresia(t *testing.T) {
	caja := pagos.NuevaCaja()
	g, err := NuevoGestor(caja)
	if err != nil {
		t.Fatal(err)
	}
	cedula := "1104116081"
	s, pago, err := g.Suscribir(cedula, PlanMensual{}, pagos.Efectivo{})
	if err != nil {
		t.Fatal(err)
	}
	if pago.Monto() != 35 || !g.EsSocioActivo(cedula) || g.SociosActivos() != 1 {
		t.Errorf("suscribir: monto=%.2f socio=%v", pago.Monto(), g.EsSocioActivo(cedula))
	}
	if _, _, err := g.Suscribir(cedula, PlanAnual{}, pagos.Efectivo{}); !errors.Is(err, ErrSuscripcionActiva) {
		t.Errorf("doble suscripción: se esperaba ErrSuscripcionActiva, llegó %v", err)
	}
	venceAntes := s.Vence()
	if _, err := g.RenovarSuscripcion(cedula, pagos.Efectivo{}); err != nil {
		t.Fatal(err)
	}
	if !s.Vence().After(venceAntes) {
		t.Error("renovar debe extender la fecha de vencimiento")
	}
	if err := g.CambiarPlan(cedula, PlanMensual{}); !errors.Is(err, ErrMismoPlan) {
		t.Errorf("se esperaba ErrMismoPlan, llegó %v", err)
	}
	if err := g.CancelarSuscripcion(cedula); err != nil {
		t.Fatal(err)
	}
	if g.EsSocioActivo(cedula) || s.Estado() != "cancelada" {
		t.Errorf("después de cancelar: socio=%v estado=%s", g.EsSocioActivo(cedula), s.Estado())
	}
	if _, err := g.BuscarSuscripcion("0000000000"); !errors.Is(err, ErrSinSuscripcion) {
		t.Errorf("se esperaba ErrSinSuscripcion, llegó %v", err)
	}
}

