// Package pedidos convierte el carrito en una compra: calcula el total,
// aplica el descuento de socio, cobra con el paquete pagos, descuenta el
// inventario y da seguimiento al estado del pedido hasta su entrega.
//
// Clases (structs) de este paquete:
//   - Linea:         un producto comprado con el precio que tenía al comprar.
//   - Pedido:        una compra confirmada y pagada.
//   - GestorPedidos: crea, busca, actualiza y cancela pedidos.
package pedidos

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"sistema-de-e-commerce/carrito"
	"sistema-de-e-commerce/pagos"
)

// Estados posibles de un pedido.
const (
	EstadoPagado    = "pagado"
	EstadoEnviado   = "enviado"
	EstadoEntregado = "entregado"
	EstadoCancelado = "cancelado"
)

// PorcentajeDescuentoSocio es el descuento para clientes con membresía activa.
const PorcentajeDescuentoSocio = 10.0

// transiciones indica a qué estados se puede pasar desde cada estado.
// Es un MAP de estado → lista (slice) de estados permitidos: la regla se
// consulta con transiciones[actual] sin escribir una cadena de if.
// Un pedido solo avanza (pagado → enviado → entregado) o se cancela
// mientras todavía no ha sido enviado.
var transiciones = map[string][]string{
	EstadoPagado:    {EstadoEnviado, EstadoCancelado},
	EstadoEnviado:   {EstadoEntregado},
	EstadoEntregado: {},
	EstadoCancelado: {},
}

// Errores del paquete.
var (
	ErrCarritoNulo        = errors.New("el pedido necesita un carrito")
	ErrCajaNula           = errors.New("el gestor de pedidos necesita una caja de pagos")
	ErrPedidoNoEncontrado = errors.New("pedido no encontrado")
	ErrEstadoInvalido     = errors.New("estado no válido (pagado, enviado, entregado, cancelado)")
	ErrTransicionInvalida = errors.New("el pedido no puede pasar a ese estado")
	ErrNoCancelable       = errors.New("solo se pueden cancelar pedidos que aún no se envían")
)

// =====================================================================
// CLASE Linea
// =====================================================================

// Linea guarda un producto comprado. El precio se copia al momento de la
// compra, para que un cambio de precio posterior no altere pedidos viejos.
type Linea struct {
	producto carrito.Vendible
	cantidad int
	precio   float64
}

// Producto devuelve el producto comprado.
func (l Linea) Producto() carrito.Vendible { return l.producto }

// Cantidad devuelve las unidades compradas.
func (l Linea) Cantidad() int { return l.cantidad }

// PrecioUnitario devuelve el precio que se pagó por unidad.
func (l Linea) PrecioUnitario() float64 { return l.precio }

// Subtotal devuelve precio por cantidad.
func (l Linea) Subtotal() float64 { return l.precio * float64(l.cantidad) }

// =====================================================================
// CLASE Pedido
// =====================================================================

// Pedido es una compra confirmada.
type Pedido struct {
	id     string
	cedula string
	// SLICE: las líneas de un pedido son una lista fija y ordenada (copia del carrito).
	lineas    []Linea
	subtotal  float64
	descuento float64
	total     float64
	estado    string
	pago      *pagos.Pago
	fecha     time.Time
}

// ---------- Getters ----------

// ID devuelve el número de pedido (PED-0001).
func (p Pedido) ID() string { return p.id }

// Cedula devuelve la cédula del cliente.
func (p Pedido) Cedula() string { return p.cedula }

// Lineas devuelve una copia de los productos comprados.
func (p Pedido) Lineas() []Linea {
	copia := make([]Linea, len(p.lineas))
	copy(copia, p.lineas) // copy copia los elementos a la nueva lista
	return copia
}

// Subtotal devuelve la suma antes del descuento.
func (p Pedido) Subtotal() float64 { return p.subtotal }

// Descuento devuelve el valor descontado.
func (p Pedido) Descuento() float64 { return p.descuento }

// Total devuelve lo que se cobró.
func (p Pedido) Total() float64 { return p.total }

// Estado devuelve el estado actual.
func (p Pedido) Estado() string { return p.estado }

// Pago devuelve el comprobante del cobro.
func (p Pedido) Pago() *pagos.Pago { return p.pago }

// Fecha devuelve la fecha de la compra.
func (p Pedido) Fecha() time.Time { return p.fecha }

// ---------- Setter con validación de transiciones ----------

// SetEstado cambia el estado solo si el paso está permitido en el mapa
// de transiciones. Por ejemplo, no se puede volver de "entregado" a "enviado".
func (p *Pedido) SetEstado(nuevo string) error {
	nuevo = strings.ToLower(strings.TrimSpace(nuevo))
	if _, existe := transiciones[nuevo]; !existe {
		return fmt.Errorf("%w: %q", ErrEstadoInvalido, nuevo)
	}
	for _, permitido := range transiciones[p.estado] {
		if permitido == nuevo {
			p.estado = nuevo
			return nil
		}
	}
	return fmt.Errorf("%w: de %s a %s", ErrTransicionInvalida, p.estado, nuevo)
}

// String muestra un resumen del pedido.
func (p Pedido) String() string {
	return fmt.Sprintf("%s  %s  total $%.2f  (%s)  pago %s", p.id, p.fecha.Format("2006-01-02 15:04"), p.total, strings.ToUpper(p.estado), p.pago.ID())
}

// =====================================================================
// CLASE GestorPedidos
// =====================================================================

// GestorPedidos crea y administra los pedidos. Usa la Caja del paquete
// pagos para cobrar y reembolsar.
type GestorPedidos struct {
	// SLICE: los pedidos se guardan en orden de creación (PED-0001, PED-0002...)
	// para mostrar historiales cronológicos; son pocos y recorrerlos es rápido.
	pedidos  []*Pedido
	contador int
	caja     *pagos.Caja
}

// NuevoGestorPedidos crea un gestor que cobra con la caja indicada.
func NuevoGestorPedidos(caja *pagos.Caja) (*GestorPedidos, error) {
	if caja == nil {
		return nil, ErrCajaNula
	}
	return &GestorPedidos{caja: caja}, nil
}

// ConfirmarPedido convierte el carrito en un pedido pagado.
//
// El orden de los pasos evita que quede un cobro sin pedido o un pedido
// sin cobro:
//  1. Validar todo lo que no cuesta dinero: carrito y stock de cada producto.
//  2. Calcular el total y aplicar 10 % de descuento si el cliente es socio.
//  3. Cobrar con la caja (aquí el método de pago puede rechazar el cobro).
//  4. Descontar el inventario de cada producto.
//  5. Guardar el pedido y vaciar el carrito.
func (g *GestorPedidos) ConfirmarPedido(c *carrito.Carrito, metodo pagos.MetodoPago, esSocio bool) (*Pedido, error) {
	if c == nil {
		return nil, ErrCarritoNulo
	}
	subtotal, err := c.CalcularTotal() // falla si el carrito está vacío
	if err != nil {
		return nil, err
	}

	// Paso 1: se revisa el stock de TODOS los productos antes de cobrar.
	lineas := []Linea{}
	for _, item := range c.Items() {
		if !item.Producto().HayStock(item.Cantidad()) {
			return nil, fmt.Errorf("%w: %s", carrito.ErrSinDisponibilidad, item.Producto().Nombre())
		}
		lineas = append(lineas, Linea{producto: item.Producto(), cantidad: item.Cantidad(), precio: item.Producto().Precio()})
	}

	// Paso 2: total con o sin descuento.
	descuento := 0.0
	if esSocio {
		descuento = redondear(subtotal * PorcentajeDescuentoSocio / 100)
	}
	total := redondear(subtotal - descuento)

	// Paso 3: cobro. El número de pedido se calcula antes para usarlo en el concepto.
	id := fmt.Sprintf("PED-%04d", g.contador+1)
	pago, err := g.caja.ProcesarPago(c.Cedula(), "pedido "+id, total, metodo)
	if err != nil {
		return nil, err
	}

	// Paso 4: se descuenta el stock. Si algo falla aquí (caso muy raro),
	// se devuelve lo ya descontado y se reembolsa el pago.
	for i, l := range lineas {
		if err := l.producto.DescontarStock(l.cantidad); err != nil {
			g.deshacer(lineas[:i], pago.ID())
			return nil, err
		}
	}

	// Paso 5: se registra el pedido y se vacía el carrito.
	g.contador++
	p := &Pedido{
		id: id, cedula: c.Cedula(), lineas: lineas,
		subtotal: redondear(subtotal), descuento: descuento, total: total,
		estado: EstadoPagado, pago: pago, fecha: time.Now(),
	}
	g.pedidos = append(g.pedidos, p)
	c.Vaciar()
	return p, nil
}

// BuscarPedido devuelve el pedido con ese número.
func (g *GestorPedidos) BuscarPedido(id string) (*Pedido, error) {
	id = strings.ToUpper(strings.TrimSpace(id))
	for _, p := range g.pedidos {
		if p.id == id {
			return p, nil
		}
	}
	return nil, fmt.Errorf("%w: %s", ErrPedidoNoEncontrado, id)
}

// HistorialPedidos devuelve los pedidos de un cliente, del más reciente al más antiguo.
func (g *GestorPedidos) HistorialPedidos(cedula string) []*Pedido {
	lista := []*Pedido{}
	for i := len(g.pedidos) - 1; i >= 0; i-- { // se recorre al revés
		if g.pedidos[i].cedula == cedula {
			lista = append(lista, g.pedidos[i])
		}
	}
	return lista
}

// ListarPedidos devuelve todos los pedidos (para la administración).
func (g *GestorPedidos) ListarPedidos() []*Pedido {
	lista := make([]*Pedido, len(g.pedidos))
	copy(lista, g.pedidos)
	return lista
}

// ActualizarEstado cambia el estado (enviado, entregado) usando el setter.
// Para cancelar se usa CancelarPedido, que además reembolsa y repone stock.
func (g *GestorPedidos) ActualizarEstado(id, estado string) error {
	p, err := g.BuscarPedido(id)
	if err != nil {
		return err
	}
	if strings.EqualFold(strings.TrimSpace(estado), EstadoCancelado) {
		return fmt.Errorf("%w: para cancelar use la opción de cancelar pedido", ErrTransicionInvalida)
	}
	return p.SetEstado(estado)
}

// CancelarPedido anula un pedido que aún no se envía: reembolsa el pago,
// devuelve las unidades al inventario y marca el pedido como cancelado.
func (g *GestorPedidos) CancelarPedido(id string) (*Pedido, error) {
	p, err := g.BuscarPedido(id)
	if err != nil {
		return nil, err
	}
	if p.estado != EstadoPagado {
		return nil, fmt.Errorf("%w (estado actual: %s)", ErrNoCancelable, p.estado)
	}
	if err := g.caja.ReembolsarPago(p.pago.ID()); err != nil {
		return nil, err
	}
	for _, l := range p.lineas {
		if err := l.producto.ReponerStock(l.cantidad); err != nil {
			return nil, fmt.Errorf("pago reembolsado, pero no se pudo reponer %s: %w", l.producto.Nombre(), err)
		}
	}
	if err := p.SetEstado(EstadoCancelado); err != nil {
		return nil, err
	}
	return p, nil
}

// deshacer repone el stock ya descontado y reembolsa el pago cuando una
// compra no pudo completarse. Si el reembolso falla, se avisa con panic
// porque el sistema quedaría en un estado inconsistente; el programa
// principal recupera ese panic con recover y muestra el mensaje.
func (g *GestorPedidos) deshacer(lineas []Linea, idPago string) {
	for _, l := range lineas {
		if err := l.producto.ReponerStock(l.cantidad); err != nil {
			panic(fmt.Sprintf("no se pudo reponer el stock de %s: %v", l.producto.Nombre(), err))
		}
	}
	if err := g.caja.ReembolsarPago(idPago); err != nil {
		panic(fmt.Sprintf("no se pudo reembolsar el pago %s: %v", idPago, err))
	}
}

// redondear deja un valor con dos decimales (centavos).
func redondear(valor float64) float64 { return math.Round(valor*100) / 100 }

