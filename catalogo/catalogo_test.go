package catalogo

// Pruebas unitarias del paquete catalogo.

import (
	"errors"
	"testing"
)

func catalogoDePrueba(t *testing.T) *Catalogo {
	t.Helper() // si falla, el error se reporta en la línea de quien llamó
	c := NuevoCatalogo()
	datos := []struct {
		codigo, nombre, categoria string
		precio                    float64
		stock                     int
	}{
		{"R001", "Camiseta dry-fit", "ropa", 18.50, 40},
		{"C001", "Zapatillas", "calzado", 65, 12},
		{"A001", "Guantes", "accesorios", 12, 5},
	}
	for _, d := range datos {
		if _, err := c.AgregarProducto(d.codigo, d.nombre, d.categoria, d.precio, d.stock); err != nil {
			t.Fatalf("no se pudo cargar %s: %v", d.codigo, err)
		}
	}
	return c
}

func TestAgregarProductoValidaciones(t *testing.T) {
	c := catalogoDePrueba(t)
	if _, err := c.AgregarProducto("R001", "Repetido", "ropa", 10, 1); !errors.Is(err, ErrArticuloExiste) {
		t.Errorf("código repetido: se esperaba ErrArticuloExiste, llegó %v", err)
	}
	if _, err := c.AgregarProducto("X001", "Raqueta", "deportes", 10, 1); !errors.Is(err, ErrCategoriaInvalida) {
		t.Errorf("categoría: se esperaba ErrCategoriaInvalida, llegó %v", err)
	}
	if _, err := c.AgregarProducto("X002", "Gorra", "accesorios", -5, 1); err == nil {
		t.Error("precio negativo: se esperaba error")
	}
}

func TestDescontarYReponerStock(t *testing.T) {
	c := catalogoDePrueba(t)
	a, err := c.BuscarProducto("A001")
	if err != nil {
		t.Fatal(err)
	}
	if err := a.DescontarStock(3); err != nil || a.Stock() != 2 {
		t.Fatalf("descontar 3: stock=%d err=%v", a.Stock(), err)
	}
	// Pedir más de lo que hay devuelve el error personalizado ErrorStock.
	err = a.DescontarStock(10)
	var es ErrorStock
	if !errors.As(err, &es) || es.Disponible != 2 || es.Pedido != 10 {
		t.Fatalf("se esperaba ErrorStock{Pedido:10, Disponible:2}, llegó %#v", err)
	}
	if a.Stock() != 2 {
		t.Errorf("un descuento fallido no debe cambiar el stock: %d", a.Stock())
	}
	if err := a.ReponerStock(5); err != nil || a.Stock() != 7 {
		t.Errorf("reponer: stock=%d err=%v", a.Stock(), err)
	}
}

func TestFiltrarProductos(t *testing.T) {
	c := catalogoDePrueba(t)
	baratos := c.FiltrarProductos(func(a *Articulo) bool { return a.Precio() <= 20 })
	if len(baratos) != 2 {
		t.Errorf("se esperaban 2 artículos de hasta $20, llegaron %d", len(baratos))
	}
	if n := len(c.ListarPorCategoria("calzado")); n != 1 {
		t.Errorf("calzado: se esperaba 1, llegaron %d", n)
	}
}

func TestActualizarPrecio(t *testing.T) {
	c := catalogoDePrueba(t)
	if err := c.ActualizarPrecio("R001", 20); err != nil {
		t.Fatal(err)
	}
	a, err := c.BuscarProducto("R001")
	if err != nil || a.Precio() != 20 {
		t.Errorf("precio no actualizado: %v %v", a, err)
	}
	if err := c.ActualizarPrecio("NOEXISTE", 20); !errors.Is(err, ErrArticuloNoEncontrado) {
		t.Errorf("se esperaba ErrArticuloNoEncontrado, llegó %v", err)
	}
}

