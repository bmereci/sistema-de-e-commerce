package pagos

// Pruebas unitarias del paquete pagos.

import (
	"errors"
	"testing"
)

// TestMetodosDePago recorre los tres métodos como la interfaz MetodoPago.
func TestMetodosDePago(t *testing.T) {
	tarjeta, err := NuevaTarjeta("4111111111111111", "Bryan Mereci")
	if err != nil {
		t.Fatal(err)
	}
	transferencia, err := NuevaTransferencia("Pichincha", "778899")
	if err != nil {
		t.Fatal(err)
	}
	casos := []struct {
		metodo   MetodoPago
		monto    float64
		rechazar bool
	}{
		{tarjeta, 499.99, false},
		{tarjeta, 500.01, true}, // límite de tarjeta $500
		{transferencia, 5000, false},
		{Efectivo{}, 1000, false},
		{Efectivo{}, 1000.5, true}, // límite de efectivo $1000
	}
	for _, c := range casos {
		err := c.metodo.Autorizar(c.monto)
		var rechazo ErrorPagoRechazado
		if c.rechazar != errors.As(err, &rechazo) {
			t.Errorf("%s con $%.2f: rechazo esperado=%v, error=%v", c.metodo.Nombre(), c.monto, c.rechazar, err)
		}
	}
	if tarjeta.Nombre() != "tarjeta ****1111" {
		t.Errorf("la tarjeta debe mostrar solo los últimos 4 dígitos: %s", tarjeta.Nombre())
	}
}

func TestValidacionesDeMetodos(t *testing.T) {
	if _, err := NuevaTarjeta("1234", "Bryan"); err == nil {
		t.Error("tarjeta de 4 dígitos: se esperaba error")
	}
	if _, err := NuevaTransferencia("Pichincha", "12"); err == nil {
		t.Error("referencia corta: se esperaba error")
	}
}

func TestCajaProcesarYReembolsar(t *testing.T) {
	caja := NuevaCaja()
	p, err := caja.ProcesarPago("1104116081", "pedido PED-0001", 37.005, Efectivo{})
	if err != nil {
		t.Fatal(err)
	}
	if p.ID() != "PAG-0001" || p.Monto() != 37.01 {
		t.Errorf("id=%s monto=%.3f (se esperaba PAG-0001 y redondeo a centavos)", p.ID(), p.Monto())
	}
	if _, err := caja.ProcesarPago("1104116081", "x", 0, Efectivo{}); !errors.Is(err, ErrMontoInvalido) {
		t.Errorf("monto 0: se esperaba ErrMontoInvalido, llegó %v", err)
	}
	if _, err := caja.ProcesarPago("1104116081", "x", 10, nil); !errors.Is(err, ErrMetodoNulo) {
		t.Errorf("método nil: se esperaba ErrMetodoNulo, llegó %v", err)
	}
	if err := caja.ReembolsarPago(p.ID()); err != nil {
		t.Fatal(err)
	}
	if err := caja.ReembolsarPago(p.ID()); !errors.Is(err, ErrPagoYaReembolsado) {
		t.Errorf("doble reembolso: se esperaba ErrPagoYaReembolsado, llegó %v", err)
	}
	total, cantidad := caja.TotalCobrado()
	if total != 0 || cantidad != 0 {
		t.Errorf("un pago reembolsado no cuenta como cobrado: total=%.2f cantidad=%d", total, cantidad)
	}
}

