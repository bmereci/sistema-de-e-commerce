// Package carrito gestiona el carrito de compras de cada usuario.
// Acepta productos del catálogo (códigos "R...") y suplementos ("S...").
package carrito

import (
	"errors"
	"fmt"

	"fitmarket/usuarios"
)

// Errores del paquete.
var (
	ErrUsuarioNil          = errors.New("el carrito necesita un usuario")
	ErrProductoNil         = errors.New("el producto no puede ser nulo")
	ErrCantidadInvalida    = errors.New("la cantidad debe ser mayor que cero")
	ErrSinDisponibilidad   = errors.New("no hay unidades disponibles")
	ErrProductoNoEnCarrito = errors.New("el producto no está en el carrito")
	ErrCarritoVacio        = errors.New("el carrito está vacío")
)

// Item es una línea del carrito: un producto Vendible y la cantidad pedida.
type Item struct {
	producto Vendible
	cantidad int
}

// Producto devuelve el producto de la línea.
func (i Item) Producto() Vendible { return i.producto }

// Cantidad devuelve las unidades pedidas.
func (i Item) Cantidad() int { return i.cantidad }

// Subtotal devuelve precio x cantidad.
func (i Item) Subtotal() float64 { return i.producto.Precio() * float64(i.cantidad) }

// Carrito contiene los productos que un usuario va a comprar.
type Carrito struct {
	propietario *usuarios.Usuario
	items       []*Item // se usa un slice para conservar el orden en que se agregan
}

// NuevoCarrito crea un carrito vacío para un usuario.
func NuevoCarrito(u *usuarios.Usuario) (*Carrito, error) {
	if u == nil {
		return nil, ErrUsuarioNil
	}
	return &Carrito{propietario: u}, nil
}

// Propietario devuelve el usuario dueño del carrito.
func (c *Carrito) Propietario() *usuarios.Usuario { return c.propietario }

// Agregar suma unidades de un producto. Si el producto ya está en el carrito,
// acumula la cantidad, pero antes comprueba que el total pedido haya en stock.
func (c *Carrito) Agregar(p Vendible, cantidad int) error {
	if p == nil {
		return ErrProductoNil
	}
	if cantidad <= 0 {
		return ErrCantidadInvalida
	}
	item := c.buscar(p.Codigo())
	total := cantidad
	if item != nil {
		total += item.cantidad
	}
	if !p.Disponible(total) {
		return fmt.Errorf("%w: %s x%d", ErrSinDisponibilidad, p.Nombre(), total)
	}
	if item != nil {
		item.cantidad = total
		return nil
	}
	c.items = append(c.items, &Item{producto: p, cantidad: cantidad})
	return nil
}

// CambiarCantidad reemplaza la cantidad de un producto que ya está en el carrito.
func (c *Carrito) CambiarCantidad(codigo string, cantidad int) error {
	item := c.buscar(codigo)
	if item == nil {
		return ErrProductoNoEnCarrito
	}
	if cantidad <= 0 {
		return ErrCantidadInvalida
	}
	if !item.producto.Disponible(cantidad) {
		return fmt.Errorf("%w: %s x%d", ErrSinDisponibilidad, item.producto.Nombre(), cantidad)
	}
	item.cantidad = cantidad
	return nil
}

// Quitar elimina un producto del carrito.
func (c *Carrito) Quitar(codigo string) error {
	for i, item := range c.items {
		if item.producto.Codigo() == codigo {
			c.items = append(c.items[:i], c.items[i+1:]...)
			return nil
		}
	}
	return ErrProductoNoEnCarrito
}

// Items devuelve una copia de las líneas del carrito. Al ser copias, quien
// las recibe no puede alterar el carrito por fuera de sus métodos.
func (c *Carrito) Items() []Item {
	copia := make([]Item, 0, len(c.items))
	for _, item := range c.items {
		copia = append(copia, *item)
	}
	return copia
}

// Total suma los subtotales de todas las líneas.
func (c *Carrito) Total() float64 {
	total := 0.0
	for _, item := range c.items {
		total += item.Subtotal()
	}
	return total
}

// EstaVacio indica si el carrito no tiene productos.
func (c *Carrito) EstaVacio() bool { return len(c.items) == 0 }

// Vaciar elimina todos los productos del carrito.
func (c *Carrito) Vaciar() { c.items = nil }

// Confirmar cierra la compra: descuenta el stock de cada producto,
// vacía el carrito y devuelve el total pagado.
//
// Se hace en dos pasadas para no dejar el inventario a medias:
//  1. Se verifica que TODOS los productos sigan disponibles.
//  2. Solo si todos lo están, se descuenta el stock de cada uno.
//
// Si un producto falla en la primera pasada, no se toca ningún stock.
func (c *Carrito) Confirmar() (float64, error) {
	if c.EstaVacio() {
		return 0, ErrCarritoVacio
	}
	for _, item := range c.items {
		if !item.producto.Disponible(item.cantidad) {
			return 0, fmt.Errorf("no se pudo confirmar: %w: %s", ErrSinDisponibilidad, item.producto.Nombre())
		}
	}
	total := c.Total()
	for _, item := range c.items {
		if err := item.producto.DescontarStock(item.cantidad); err != nil {
			return 0, fmt.Errorf("no se pudo confirmar: %w", err)
		}
	}
	c.Vaciar()
	return total, nil
}

// buscar es un método privado que localiza una línea por código de producto.
func (c *Carrito) buscar(codigo string) *Item {
	for _, item := range c.items {
		if item.producto.Codigo() == codigo {
			return item
		}
	}
	return nil
}
