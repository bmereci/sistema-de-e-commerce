package soporte

// Pruebas unitarias del paquete soporte.

import (
	"errors"
	"testing"
)

func TestCicloDeTicket(t *testing.T) {
	m := NuevaMesaAyuda()
	if _, err := m.CrearTicket("1712345678", "consulta", "corto"); !errors.Is(err, ErrMensajeCorto) {
		t.Errorf("mensaje corto: se esperaba ErrMensajeCorto, llegó %v", err)
	}
	if _, err := m.CrearTicket("1712345678", "felicitación", "un mensaje suficientemente largo"); !errors.Is(err, ErrTipoInvalido) {
		t.Errorf("tipo: se esperaba ErrTipoInvalido, llegó %v", err)
	}
	tk, err := m.CrearTicket("1712345678", "consulta", "¿Tienen proteína de vainilla?")
	if err != nil {
		t.Fatal(err)
	}
	if tk.ID() != "TCK-0001" || tk.Estado() != EstadoAbierto {
		t.Errorf("id=%s estado=%s", tk.ID(), tk.Estado())
	}
	if err := m.ResponderTicket(tk.ID(), ""); !errors.Is(err, ErrRespuestaVacia) {
		t.Errorf("se esperaba ErrRespuestaVacia, llegó %v", err)
	}
	if err := m.ResponderTicket(tk.ID(), "Llega la próxima semana"); err != nil || tk.Estado() != EstadoRespondido {
		t.Errorf("responder: estado=%s err=%v", tk.Estado(), err)
	}
	if err := m.CerrarTicket(tk.ID()); err != nil {
		t.Fatal(err)
	}
	if err := m.ResponderTicket(tk.ID(), "otra respuesta"); !errors.Is(err, ErrTicketCerrado) {
		t.Errorf("responder cerrado: se esperaba ErrTicketCerrado, llegó %v", err)
	}
}

func TestListarPorEstado(t *testing.T) {
	m := NuevaMesaAyuda()
	for _, msg := range []string{"primer mensaje largo", "segundo mensaje largo"} {
		if _, err := m.CrearTicket("1712345678", "sugerencia", msg); err != nil {
			t.Fatal(err)
		}
	}
	abiertos, err := m.ListarPorEstado(EstadoAbierto)
	if err != nil || len(abiertos) != 2 {
		t.Errorf("abiertos=%d err=%v", len(abiertos), err)
	}
	if _, err := m.ListarPorEstado("perdido"); !errors.Is(err, ErrEstadoInvalido) {
		t.Errorf("se esperaba ErrEstadoInvalido, llegó %v", err)
	}
}

func TestEstadosTicketEsArray(t *testing.T) {
	if len(EstadosTicket) != 3 {
		t.Fatalf("se esperaban 3 estados, hay %d", len(EstadosTicket))
	}
	for _, e := range EstadosTicket {
		if !estadoValido(e) {
			t.Errorf("%q debería ser válido", e)
		}
	}
	if estadoValido("perdido") {
		t.Error("un estado inventado no debe ser válido")
	}
}

