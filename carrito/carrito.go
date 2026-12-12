// Package carrito gestiona el carrito de compras de cada usuario.
// Acepta productos del catálogo (códigos "R...") y suplementos ("S...").

// Interfaz de este paquete:
//   - Vendible: lo que debe saber hacer cualquier producto para poder
//     entrar al carrito. La cumplen catalogo.Articulo y suplementos.Suplemento.
//
// Clases (structs) de este paquete:
//   - Item:    una línea del carrito (un producto y su cantidad).
//   - Carrito: los productos que un cliente va a comprar.
package carrito

import (
	"errors"
	"fmt"
	"strings"
)

// =====================================================================
// INTERFAZ Vendible
// =====================================================================

// Vendible es una interfaz: una lista de métodos que un tipo debe tener.
// En Go no se escribe "implements"; cualquier tipo que tenga estos
// métodos cumple la interfaz automáticamente. Artículos y suplementos
// los tienen (heredados de catalogo.Producto), así que el carrito puede
// guardar ambos sin conocer sus paquetes. A esto se le llama polimorfismo:
// el carrito trata igual a una camiseta y a una proteina.

type Vendible interface {
	Codigo() string
	Nombre() string
	Precio() float64
	HayStock(cantidad int) bool
	DescontarStock(cantidad int) error
	ReponerStock(cantidad int) error
}

// Errores del paquete.
var (
	ErrCedulaVacia         = errors.New("el carrito necesita la cédula del cliente")
	ErrProductoNulo        = errors.New("el producto no puede ser nulo")
	ErrCantidadInvalida    = errors.New("la cantidad debe ser mayor que cero")
	ErrSinDisponibilidad   = errors.New("no hay unidades disponibles para esa cantidad")
	ErrProductoNoEnCarrito = errors.New("el producto no está en el carrito")
	ErrCarritoVacio        = errors.New("el carrito está vacío")
)

// =====================================================================
// CLASE Item
// =====================================================================

// Item es una línea del carrito: qué producto y cuántas unidades.
// El campo producto es de tipo Vendible (la interfaz), no de un tipo concreto.
type Item struct {
	producto Vendible
	cantidad int
}

// Producto devuelve el producto de la línea.
func (i Item) Producto() Vendible { return i.producto }

// Cantidad devuelve las unidades pedidas.
func (i Item) Cantidad() int { return i.cantidad }

// Subtotal devuelve precio unitario por cantidad.
func (i Item) Subtotal() float64 { return i.producto.Precio() * float64(i.cantidad) }

// =====================================================================
// CLASE Carrito
// =====================================================================

// Carrito guarda los productos que un cliente va a comprar.
// Los ítems se guardan en un slice (lista) para conservar el orden en
// que el cliente los agregó.
type Carrito struct {
	cedula string  // cédula del dueño del carrito
	// SLICE: el carrito es una lista corta que muestra en el orden en el que el
	// cliente agregó los productos; recorrerla para buscar un código es barato.
	items  []*Item // líneas del carrito
}

// NuevoCarrito crea un carrito vacío para el cliente con esa cédula.
func NuevoCarrito(cedula string) (*Carrito, error) {
	if strings.TrimSpace(cedula) == "" {
		return nil, ErrCedulaVacia
	}
	return &Carrito{cedula: cedula}, nil
}

// Cedula devuelve la cédula del dueño del carrito.
func (c *Carrito) Cedula() string { return c.cedula }

// AgregarAlCarrito suma unidades de un producto.
// Si el producto ya estaba en el carrito, se acumula la cantidad; antes
// de guardar se verifica que el TOTAL pedido haya en stock.
func (c *Carrito) AgregarAlCarrito(p Vendible, cantidad int) error {
	if p == nil {
		return ErrProductoNulo
	}
	if cantidad <= 0 {
		return ErrCantidadInvalida
	}
	existente := c.buscar(p.Codigo()) // nil si todavía no está en el carrito
	total := cantidad
	if existente != nil {
		total += existente.cantidad
	}
	if !p.HayStock(total) {
		return fmt.Errorf("%w: %s x%d", ErrSinDisponibilidad, p.Nombre(), total)
	}
	if existente != nil {
		existente.cantidad = total
		return nil
	}
	c.items = append(c.items, &Item{producto: p, cantidad: cantidad})
	return nil
}

// QuitarDelCarrito elimina un producto del carrito.
func (c *Carrito) QuitarDelCarrito(codigo string) error {
	for posicion, item := range c.items {
		if strings.EqualFold(item.producto.Codigo(), strings.TrimSpace(codigo)) {
			// Se arma un slice nuevo con todo lo anterior y todo lo posterior a la posición.
			c.items = append(c.items[:posicion], c.items[posicion+1:]...)
			return nil
		}
	}
	return fmt.Errorf("%w: %s", ErrProductoNoEnCarrito, codigo)
}

// Items devuelve una COPIA de las líneas. Al ser copias, quien las
// recibe no puede cambiar el carrito sin pasar por sus métodos (encapsulación).
func (c *Carrito) Items() []Item {
	copia := make([]Item, 0, len(c.items))
	for _, item := range c.items {
		copia = append(copia, *item) // *item copia el valor, no el puntero
	}
	return copia
}

// CalcularTotal suma los subtotales. Devuelve error si el carrito está vacío.
func (c *Carrito) CalcularTotal() (float64, error) {
	if c.EstaVacio() {
		return 0, ErrCarritoVacio
	}
	total := 0.0
	for _, item := range c.items {
		total += item.Subtotal()
	}
	return total, nil
}

// EstaVacio indica si el carrito no tiene productos.
func (c *Carrito) EstaVacio() bool { return len(c.items) == 0 }

// Vaciar elimina todos los productos del carrito.
func (c *Carrito) Vaciar() { c.items = nil }

// buscar es un método privado: devuelve la línea de un producto o nil.
func (c *Carrito) buscar(codigo string) *Item {
	for _, item := range c.items {
		if strings.EqualFold(item.producto.Codigo(), codigo) {
			return item
		}
	}
	return nil
}
