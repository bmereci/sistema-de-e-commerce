package pedidos

// Pruebas unitarias del paquete pedidos.

import (
	"errors"
	"testing"

	"sistema-de-e-commerce/carrito"
	"sistema-de-e-commerce/catalogo"
	"sistema-de-e-commerce/pagos"
)

// escenario prepara una caja, un gestor, un artículo y un carrito con 2 unidades.
func escenario(t *testing.T, precio float64, stock int) (*GestorPedidos, *pagos.Caja, *catalogo.Articulo, *carrito.Carrito) {
	t.Helper()
	caja := pagos.NuevaCaja()
	g, err := NuevoGestorPedidos(caja)
	if err != nil {
		t.Fatal(err)
	}
	a, err := catalogo.NuevoArticulo("C001", "Zapatillas", "calzado", precio, stock)
	if err != nil {
		t.Fatal(err)
	}
	c, err := carrito.NuevoCarrito("1104116081")
	if err != nil {
		t.Fatal(err)
	}
	if err := c.AgregarAlCarrito(a, 2); err != nil {
		t.Fatal(err)
	}
	return g, caja, a, c
}

func TestConfirmarPedidoConDescuentoDeSocio(t *testing.T) {
	g, _, a, c := escenario(t, 65, 12)
	p, err := g.ConfirmarPedido(c, pagos.Efectivo{}, true)
	if err != nil {
		t.Fatal(err)
	}
	if p.Subtotal() != 130 || p.Descuento() != 13 || p.Total() != 117 {
		t.Errorf("subtotal=%.2f descuento=%.2f total=%.2f", p.Subtotal(), p.Descuento(), p.Total())
	}
	if a.Stock() != 10 || !c.EstaVacio() || p.Estado() != EstadoPagado {
		t.Errorf("después de comprar: stock=%d carritoVacío=%v estado=%s", a.Stock(), c.EstaVacio(), p.Estado())
	}
}

// TestPagoRechazadoNoTocaElStock: si el banco rechaza, nada debe cambiar.
func TestPagoRechazadoNoTocaElStock(t *testing.T) {
	g, caja, a, c := escenario(t, 300, 12) // 2 × 300 = 600 > límite de tarjeta
	tarjeta, err := pagos.NuevaTarjeta("4111111111111111", "Ana")
	if err != nil {
		t.Fatal(err)
	}
	_, err = g.ConfirmarPedido(c, tarjeta, false)
	var rechazo pagos.ErrorPagoRechazado
	if !errors.As(err, &rechazo) {
		t.Fatalf("se esperaba ErrorPagoRechazado, llegó %v", err)
	}
	if a.Stock() != 12 || c.EstaVacio() || len(caja.PagosDeUsuario("1104116081")) != 0 {
		t.Errorf("un pago rechazado cambió datos: stock=%d carritoVacío=%v", a.Stock(), c.EstaVacio())
	}
}

func TestTransicionesDeEstado(t *testing.T) {
	g, _, _, c := escenario(t, 10, 12)
	p, err := g.ConfirmarPedido(c, pagos.Efectivo{}, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := g.ActualizarEstado(p.ID(), EstadoEntregado); !errors.Is(err, ErrTransicionInvalida) {
		t.Errorf("pagado → entregado debe ser inválido, llegó %v", err)
	}
	for _, e := range []string{EstadoEnviado, EstadoEntregado} {
		if err := g.ActualizarEstado(p.ID(), e); err != nil {
			t.Fatalf("→ %s: %v", e, err)
		}
	}
	if _, err := g.CancelarPedido(p.ID()); !errors.Is(err, ErrNoCancelable) {
		t.Errorf("un pedido entregado no se cancela, llegó %v", err)
	}
}

func TestCancelarReembolsaYRepone(t *testing.T) {
	g, caja, a, c := escenario(t, 10, 12)
	p, err := g.ConfirmarPedido(c, pagos.Efectivo{}, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := g.CancelarPedido(p.ID()); err != nil {
		t.Fatal(err)
	}
	pago, err := caja.BuscarPago(p.Pago().ID())
	if err != nil || !pago.Reembolsado() || a.Stock() != 12 {
		t.Errorf("cancelar: reembolsado=%v stock=%d err=%v", pago.Reembolsado(), a.Stock(), err)
	}
}

