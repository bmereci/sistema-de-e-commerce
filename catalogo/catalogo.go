// Package catalogo maneja la ropa deportiva, el calzado y los accesorios
// de la tienda del gimnasio (camisetas, licras, guantes, tomatodos, cinturones).
//
// Clases (structs) de este paquete:
//   - Producto: datos comunes a todo lo que se vende (código, nombre,
//     precio y stock). Es la "clase base" que se incrusta en otras.
//   - Articulo: un producto del catálogo con su categoría. Incrusta a Producto.
//   - Catalogo: guarda los artículos y permite agregarlos, buscarlos y filtrarlos.
//
// Tipo de error propio:
//   - ErrorStock: indica que no hay unidades suficientes de un producto.
package catalogo

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// =====================================================================
// ERRORES DEL PAQUETE
// =====================================================================

var (
	ErrDatoInvalido         = errors.New("dato no válido")
	ErrCategoriaInvalida    = errors.New("categoría no válida (ropa, calzado, accesorios)")
	ErrArticuloExiste       = errors.New("ya existe un producto con ese código")
	ErrArticuloNoEncontrado = errors.New("producto no encontrado")
	ErrCantidadInvalida     = errors.New("la cantidad debe ser mayor que cero")
)

// ErrorStock es un error propio que guarda cuántas unidades se pidieron
// y cuántas hay. Así quien lo recibe puede, por ejemplo, ofrecer las
// unidades disponibles en lugar de solo mostrar un mensaje.
// Sus campos son públicos a propósito: un error es un dato de solo lectura
// que el programa principal consulta (con errors.As) para dar un mensaje claro.
type ErrorStock struct {
	Producto   string // nombre del producto
	Pedido     int    // unidades que se intentaron vender
	Disponible int    // unidades que realmente hay
}

// Error cumple la interfaz error.
func (e ErrorStock) Error() string {
	return fmt.Sprintf("stock insuficiente de %s: se pidieron %d y hay %d", e.Producto, e.Pedido, e.Disponible)
}

// categoriasValidas se usa como un conjunto: si la categoría está en el
// map con valor true, es válida.
var categoriasValidas = map[string]bool{"ropa": true, "calzado": true, "accesorios": true}

// =====================================================================
// CLASE Producto (clase base)
// =====================================================================

// Producto agrupa los datos que tiene cualquier cosa que se vende.
// Go no tiene herencia; en su lugar, Producto se INCRUSTA dentro de
// Articulo (y de suplementos.Suplemento). Así esas clases reciben
// automáticamente todos los campos y métodos de Producto.
type Producto struct {
	codigo string  // código único, ej. "R001"
	nombre string  // nombre comercial
	precio float64 // precio unitario en dólares
	stock  int     // unidades disponibles
}

// NuevoProducto es el constructor de la clase base. Lo usan el
// constructor de Articulo y el de suplementos.Suplemento.
func NuevoProducto(codigo, nombre string, precio float64, stock int) (*Producto, error) {
	codigo = strings.ToUpper(strings.TrimSpace(codigo))
	if codigo == "" {
		return nil, fmt.Errorf("%w: el código no puede estar vacío", ErrDatoInvalido)
	}
	p := &Producto{codigo: codigo}
	if err := p.SetNombre(nombre); err != nil {
		return nil, err
	}
	if err := p.SetPrecio(precio); err != nil {
		return nil, err
	}
	if err := p.SetStock(stock); err != nil {
		return nil, err
	}
	return p, nil
}

// ---------- Getters ----------

// Codigo devuelve el código del producto.
func (p Producto) Codigo() string { return p.codigo }

// Nombre devuelve el nombre del producto.
func (p Producto) Nombre() string { return p.nombre }

// Precio devuelve el precio unitario.
func (p Producto) Precio() float64 { return p.precio }

// Stock devuelve las unidades disponibles.
func (p Producto) Stock() int { return p.stock }

// ---------- Setters (validan antes de guardar) ----------

// SetNombre cambia el nombre; no puede quedar vacío.
func (p *Producto) SetNombre(nombre string) error {
	nombre = strings.TrimSpace(nombre)
	if nombre == "" {
		return fmt.Errorf("%w: el nombre no puede estar vacío", ErrDatoInvalido)
	}
	p.nombre = nombre
	return nil
}

// SetPrecio cambia el precio; debe ser mayor que cero.
func (p *Producto) SetPrecio(precio float64) error {
	if precio <= 0 {
		return fmt.Errorf("%w: el precio debe ser mayor que cero", ErrDatoInvalido)
	}
	p.precio = precio
	return nil
}

// SetStock fija las unidades disponibles; no puede ser negativo.
func (p *Producto) SetStock(stock int) error {
	if stock < 0 {
		return fmt.Errorf("%w: el stock no puede ser negativo", ErrDatoInvalido)
	}
	p.stock = stock
	return nil
}

// ---------- Comportamiento del inventario ----------

// HayStock indica si se pueden vender esa cantidad de unidades.
func (p Producto) HayStock(cantidad int) bool {
	return cantidad > 0 && p.stock >= cantidad
}

// DescontarStock resta las unidades vendidas. Si no alcanzan, devuelve
// un ErrorStock con el detalle y NO cambia el stock.
func (p *Producto) DescontarStock(cantidad int) error {
	if cantidad <= 0 {
		return ErrCantidadInvalida
	}
	if p.stock < cantidad {
		return ErrorStock{Producto: p.nombre, Pedido: cantidad, Disponible: p.stock}
	}
	p.stock -= cantidad
	return nil
}

// ReponerStock devuelve unidades al inventario (por ejemplo, al cancelar un pedido).
func (p *Producto) ReponerStock(cantidad int) error {
	if cantidad <= 0 {
		return ErrCantidadInvalida
	}
	p.stock += cantidad
	return nil
}

// =====================================================================
// CLASE Articulo (incrusta a Producto)
// =====================================================================

// Articulo es una prenda, calzado o accesorio de la tienda.
// La línea "Producto" sin nombre de campo es el INCRUSTADO: Articulo
// tiene todos los campos y métodos de Producto (Codigo, Precio,
// SetPrecio, DescontarStock...) y además su propia categoría.
type Articulo struct {
	Producto
	categoria string // ropa, calzado o accesorios
}

// NuevoArticulo crea un artículo: primero arma el Producto base y luego
// valida la categoría propia del artículo.
func NuevoArticulo(codigo, nombre, categoria string, precio float64, stock int) (*Articulo, error) {
	base, err := NuevoProducto(codigo, nombre, precio, stock)
	if err != nil {
		return nil, err
	}
	a := &Articulo{Producto: *base} // *base copia los datos del producto base
	if err := a.SetCategoria(categoria); err != nil {
		return nil, err
	}
	return a, nil
}

// Categoria devuelve la categoría del artículo.
func (a Articulo) Categoria() string { return a.categoria }

// SetCategoria cambia la categoría; solo acepta las categorías válidas.
func (a *Articulo) SetCategoria(categoria string) error {
	categoria = strings.ToLower(strings.TrimSpace(categoria))
	if !categoriasValidas[categoria] {
		return ErrCategoriaInvalida
	}
	a.categoria = categoria
	return nil
}

// String muestra el artículo en una línea, alineado en columnas.
func (a Articulo) String() string {
	return fmt.Sprintf("%-5s %-30s %-11s $%7.2f  stock: %d", a.codigo, a.nombre, a.categoria, a.precio, a.stock)
}

// =====================================================================
// CLASE Catalogo
// =====================================================================

// Catalogo guarda todos los artículos de la tienda, usando el código como clave.
type Catalogo struct {
	// MAP (código → artículo): el cliente y el carrito buscan siempre por código
	// (R001, A001...). El map da búsqueda directa y evita códigos repetidos.
	// Para mostrar la lista ordenada se copian los valores y se ordenan con sort.
	articulos map[string]*Articulo
}

// NuevoCatalogo crea un catálogo vacío.
func NuevoCatalogo() *Catalogo {
	return &Catalogo{articulos: make(map[string]*Articulo)}
}

// AgregarProducto crea un artículo con los datos recibidos y lo guarda.
// No permite códigos repetidos.
func (c *Catalogo) AgregarProducto(codigo, nombre, categoria string, precio float64, cantidad int) (*Articulo, error) {
	nuevo, err := NuevoArticulo(codigo, nombre, categoria, precio, cantidad)
	if err != nil {
		return nil, err
	}
	if _, existe := c.articulos[nuevo.codigo]; existe {
		return nil, fmt.Errorf("%w: %s", ErrArticuloExiste, nuevo.codigo)
	}
	c.articulos[nuevo.codigo] = nuevo
	return nuevo, nil
}

// BuscarProducto devuelve el artículo con ese código (sin importar mayúsculas).
func (c *Catalogo) BuscarProducto(codigo string) (*Articulo, error) {
	codigo = strings.ToUpper(strings.TrimSpace(codigo))
	a, existe := c.articulos[codigo]
	if !existe {
		return nil, fmt.Errorf("%w: %s", ErrArticuloNoEncontrado, codigo)
	}
	return a, nil
}

// ActualizarPrecio busca el artículo y cambia su precio con el setter,
// que se encarga de rechazar precios negativos o en cero.
func (c *Catalogo) ActualizarPrecio(codigo string, precioNuevo float64) error {
	a, err := c.BuscarProducto(codigo)
	if err != nil {
		return err
	}
	return a.SetPrecio(precioNuevo)
}

// EliminarProducto retira un artículo del catálogo.
func (c *Catalogo) EliminarProducto(codigo string) error {
	a, err := c.BuscarProducto(codigo)
	if err != nil {
		return err
	}
	delete(c.articulos, a.codigo)
	return nil
}

// FiltrarProductos es una función de orden superior: recibe otra función
// (criterio) que decide si un artículo se incluye o no. Así se puede
// filtrar por precio, por stock o por cualquier regla sin escribir un
// método nuevo para cada caso. El resultado sale ordenado por código.
func (c *Catalogo) FiltrarProductos(criterio func(*Articulo) bool) []*Articulo {
	resultado := []*Articulo{}
	for _, a := range c.articulos {
		if criterio(a) {
			resultado = append(resultado, a)
		}
	}
	sort.Slice(resultado, func(i, j int) bool { return resultado[i].codigo < resultado[j].codigo })
	return resultado
}

// ListarProductos devuelve todos los artículos (criterio que siempre es verdadero).
func (c *Catalogo) ListarProductos() []*Articulo {
	return c.FiltrarProductos(func(*Articulo) bool { return true })
}

// ListarPorCategoria devuelve los artículos de una categoría.
func (c *Catalogo) ListarPorCategoria(categoria string) []*Articulo {
	categoria = strings.ToLower(strings.TrimSpace(categoria))
	return c.FiltrarProductos(func(a *Articulo) bool { return a.categoria == categoria })
}

