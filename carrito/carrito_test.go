package carrito

// Pruebas unitarias del paquete carrito.
// Se usa un producto FALSO que cumple la interfaz Vendible: así el carrito
// se prueba sin depender de los paquetes catalogo o suplementos.

import (
	"errors"
	"testing"
)

// productoFalso implementa Vendible solo para las pruebas.
type productoFalso struct {
	codigo string
	precio float64
	stock  int
}

func (p *productoFalso) Codigo() string             { return p.codigo }
func (p *productoFalso) Nombre() string             { return "Producto " + p.codigo }
func (p *productoFalso) Precio() float64            { return p.precio }
func (p *productoFalso) HayStock(cantidad int) bool { return cantidad <= p.stock }
func (p *productoFalso) DescontarStock(cantidad int) error {
	p.stock -= cantidad
	return nil
}
func (p *productoFalso) ReponerStock(cantidad int) error {
	p.stock += cantidad
	return nil
}

func TestCarritoAcumulaYCalculaTotal(t *testing.T) {
	c, err := NuevoCarrito("1712345678")
	if err != nil {
		t.Fatal(err)
	}
	camiseta := &productoFalso{"R001", 18.50, 10}
	guantes := &productoFalso{"A001", 12, 5}
	for _, paso := range []struct {
		p Vendible
		n int
	}{{camiseta, 2}, {guantes, 1}, {camiseta, 1}} {
		if err := c.AgregarAlCarrito(paso.p, paso.n); err != nil {
			t.Fatalf("agregar %s: %v", paso.p.Codigo(), err)
		}
	}
	if len(c.Items()) != 2 {
		t.Errorf("el mismo producto debe acumularse en una línea: %d líneas", len(c.Items()))
	}
	total, err := c.CalcularTotal()
	if err != nil || total != 18.50*3+12 {
		t.Errorf("total = %.2f, err = %v", total, err)
	}
}

func TestCarritoErrores(t *testing.T) {
	c, err := NuevoCarrito("1712345678")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.CalcularTotal(); !errors.Is(err, ErrCarritoVacio) {
		t.Errorf("carrito vacío: se esperaba ErrCarritoVacio, llegó %v", err)
	}
	guantes := &productoFalso{"A001", 12, 5}
	if err := c.AgregarAlCarrito(guantes, 0); !errors.Is(err, ErrCantidadInvalida) {
		t.Errorf("cantidad 0: se esperaba ErrCantidadInvalida, llegó %v", err)
	}
	if err := c.AgregarAlCarrito(guantes, 4); err != nil {
		t.Fatal(err)
	}
	// 4 en el carrito + 2 más = 6 > 5 disponibles
	if err := c.AgregarAlCarrito(guantes, 2); !errors.Is(err, ErrSinDisponibilidad) {
		t.Errorf("se esperaba ErrSinDisponibilidad, llegó %v", err)
	}
	if err := c.AgregarAlCarrito(nil, 1); !errors.Is(err, ErrProductoNulo) {
		t.Errorf("producto nil: se esperaba ErrProductoNulo, llegó %v", err)
	}
	if err := c.QuitarDelCarrito("NOEXISTE"); !errors.Is(err, ErrProductoNoEnCarrito) {
		t.Errorf("se esperaba ErrProductoNoEnCarrito, llegó %v", err)
	}
	if _, err := NuevoCarrito(""); !errors.Is(err, ErrCedulaVacia) {
		t.Errorf("se esperaba ErrCedulaVacia, llegó %v", err)
	}
}

func TestItemsDevuelveCopia(t *testing.T) {
	c, err := NuevoCarrito("1712345678")
	if err != nil {
		t.Fatal(err)
	}
	if err := c.AgregarAlCarrito(&productoFalso{"R001", 10, 5}, 1); err != nil {
		t.Fatal(err)
	}
	copia := c.Items()
	copia[0] = Item{} // modificar la copia no debe afectar al carrito (encapsulación)
	if c.Items()[0].Cantidad() != 1 {
		t.Error("Items() expone el slice interno del carrito")
	}
}

