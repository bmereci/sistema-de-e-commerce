// Package carrito modela el carrito de compras de un usuario.
//
// Clases (structs) del paquete:
//   - Item:    una línea del carrito (un producto y su cantidad).
//   - Carrito: los productos que un usuario va a comprar.
//
// Interfaz del paquete:
//   - Vendible: lo que debe saber hacer cualquier producto para entrar al carrito.
package carrito

// Vendible es la interfaz que deben cumplir los productos que se pueden comprar.
//
// En Go una interfaz se cumple de forma implícita: catalogo.Articulo y
// suplementos.Suplemento tienen estos cinco métodos, así que ambos son
// Vendible sin declararlo. Gracias a esto el carrito trata igual a una
// camiseta y a una proteína (polimorfismo) y no necesita importar los
// paquetes catalogo ni suplementos.
type Vendible interface {
	Codigo() string
	Nombre() string
	Precio() float64
	Disponible(cantidad int) bool
	DescontarStock(cantidad int) error
}

