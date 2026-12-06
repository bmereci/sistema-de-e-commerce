package main

import (
	"errors"
	"fmt"
	"strings"

	"sistema-de-e-commerce/carrito"
	"sistema-de-e-commerce/catalogo"
	"sistema-de-e-commerce/pagos"
	"sistema-de-e-commerce/suplementos"
)

// Este archivo contiene las opciones de la tienda: ver productos,
// carrito de compras, confirmar compra y pedidos.

// =====================================================================
// Ver productos
// =====================================================================

// mostrarArticulos imprime una lista de artículos en forma de tabla.
func (a *Aplicacion) mostrarArticulos(encabezado string, lista []*catalogo.Articulo) {
	titulo(encabezado)
	if len(lista) == 0 {
		fmt.Println("  No hay artículos con ese filtro.")
		return
	}
	fmt.Printf("  %-5s %-30s %-11s %8s\n", "COD.", "NOMBRE", "CATEGORÍA", "PRECIO")
	for _, art := range lista {
		fmt.Println(" ", art) // usa el método String() de Articulo
	}
}

// mostrarSuplementos imprime una lista de suplementos.
func (a *Aplicacion) mostrarSuplementos(encabezado string, lista []*suplementos.Suplemento) {
	titulo(encabezado)
	if len(lista) == 0 {
		fmt.Println("  No hay suplementos con ese filtro.")
		return
	}
	fmt.Printf("  %-5s %-26s %-11s %-13s %8s\n", "COD.", "NOMBRE", "TIPO", "SABOR", "PRECIO")
	for _, s := range lista {
		fmt.Println(" ", s)
	}
}

// menuArticulos permite ver el catálogo completo o filtrarlo.
func (a *Aplicacion) menuArticulos() {
	fmt.Println("\n  1. Ver todos   2. Por categoría   3. Por precio máximo")
	switch a.consola.LeerEntero("Elija una opción: ") {
	case 1:
		a.mostrarArticulos("ROPA, CALZADO Y ACCESORIOS", a.catalogo.ListarProductos())
	case 2:
		categoria := a.consola.LeerTexto("Categoría (ropa, calzado, accesorios): ")
		a.mostrarArticulos("CATEGORÍA: "+strings.ToUpper(categoria), a.catalogo.ListarPorCategoria(categoria))
	case 3:
		maximo := a.consola.LeerDecimal("Precio máximo: $")
		// Función de orden superior: se envía al catálogo la regla de filtrado.
		baratos := a.catalogo.FiltrarProductos(func(art *catalogo.Articulo) bool {
			return art.Precio() <= maximo
		})
		a.mostrarArticulos(fmt.Sprintf("ARTÍCULOS DE HASTA $%.2f", maximo), baratos)
	default:
		fmt.Println("   [ERROR] Opción no válida.")
	}
	a.consola.Pausa()
}

// menuSuplementos permite ver todos los suplementos o filtrarlos por tipo.
func (a *Aplicacion) menuSuplementos() {
	fmt.Println("\n  1. Ver todos   2. Por tipo")
	switch a.consola.LeerEntero("Elija una opción: ") {
	case 1:
		a.mostrarSuplementos("SUPLEMENTOS", a.inventario.ListarSuplementos())
	case 2:
		tipo := a.consola.LeerTexto("Tipo (proteina, creatina, preentreno, vitaminas, aminoacidos): ")
		a.mostrarSuplementos("TIPO: "+strings.ToUpper(tipo), a.inventario.ListarPorTipo(tipo))
	default:
		fmt.Println("   [ERROR] Opción no válida.")
	}
	a.consola.Pausa()
}

// =====================================================================
// Carrito
// =====================================================================

// conStock es una interfaz pequeña que se usa con una aserción de tipo
// para preguntar a un producto cuántas unidades tiene. Articulo y
// Suplemento la cumplen gracias al Producto que llevan incrustado.
type conStock interface {
	Stock() int
}

// agregarAlCarrito pide un código y una cantidad y los agrega al carrito.
// Si no hay unidades suficientes, ofrece agregar las disponibles
// (el error no se ignora: se informa y se propone una acción).
func (a *Aplicacion) agregarAlCarrito() {
	titulo("AGREGAR AL CARRITO")
	c, err := a.carritoDeSesion()
	if err != nil {
		mostrarError(err)
		return
	}
	codigo := a.consola.LeerTexto("Código del producto (ej. R001 o S001): ")
	producto, err := a.buscarVendible(codigo)
	if err != nil {
		mostrarError(err)
		a.consola.Pausa()
		return
	}
	// Aserción de tipo: si el producto es en realidad un Suplemento vencido,
	// se informa ese motivo concreto y no se pide la cantidad.
	if sup, esSuplemento := producto.(*suplementos.Suplemento); esSuplemento && sup.EstaVencido() {
		mostrarError(fmt.Errorf("%w: %s", suplementos.ErrVencido, sup.Nombre()))
		a.consola.Pausa()
		return
	}
	cantidad := a.consola.LeerEntero("Cantidad: ")

	err = c.AgregarAlCarrito(producto, cantidad)
	if err == nil {
		exito("%d x %s agregado(s) al carrito.", cantidad, producto.Nombre())
		a.consola.Pausa()
		return
	}
	mostrarError(err)

	// Acción alternativa: si el problema es el stock, se ofrecen las unidades disponibles.
	// La aserción de tipo producto.(conStock) pregunta si el producto tiene el método Stock().
	if errors.Is(err, carrito.ErrSinDisponibilidad) {
		if conUnidades, ok := producto.(conStock); ok && conUnidades.Stock() > 0 && producto.HayStock(conUnidades.Stock()) {
			disponibles := conUnidades.Stock()
			if a.consola.Confirmar(fmt.Sprintf("   Hay %d disponibles. ¿Desea agregar esas unidades?", disponibles)) {
				if err := c.AgregarAlCarrito(producto, disponibles); err != nil {
					mostrarError(err)
				} else {
					exito("%d x %s agregado(s) al carrito.", disponibles, producto.Nombre())
				}
			}
		}
	}
	a.consola.Pausa()
}

// describir usa un "type switch" para mostrar un dato distinto según la
// clase concreta del producto: la categoría de un artículo o el tipo y
// vencimiento de un suplemento.
func describir(producto carrito.Vendible) string {
	switch p := producto.(type) {
	case *catalogo.Articulo:
		return p.Categoria()
	case *suplementos.Suplemento:
		return p.Tipo() + ", vence " + p.Vence().Format(suplementos.FormatoFecha)
	default:
		return "producto"
	}
}

// mostrarCarrito imprime el contenido del carrito y devuelve el total.
func (a *Aplicacion) mostrarCarrito(c *carrito.Carrito) (float64, error) {
	total, err := c.CalcularTotal()
	if err != nil {
		return 0, err
	}
	fmt.Printf("  %-5s %-28s %-30s %8s %5s %9s\n", "COD.", "PRODUCTO", "DETALLE", "PRECIO", "CANT.", "SUBTOTAL")
	for _, item := range c.Items() {
		p := item.Producto()
		fmt.Printf("  %-5s %-28s %-30s %8.2f %5d %9.2f\n", p.Codigo(), p.Nombre(), describir(p), p.Precio(), item.Cantidad(), item.Subtotal())
	}
	fmt.Printf("  %80s $%.2f\n", "TOTAL:", total)
	return total, nil
}

// verCarrito muestra el carrito y permite quitar productos.
func (a *Aplicacion) verCarrito() {
	titulo("MI CARRITO")
	c, err := a.carritoDeSesion()
	if err != nil {
		mostrarError(err)
		return
	}
	if _, err := a.mostrarCarrito(c); err != nil {
		mostrarError(err)
		a.consola.Pausa()
		return
	}
	if a.consola.Confirmar("\n¿Desea quitar algún producto?") {
		codigo := a.consola.LeerTexto("Código del producto a quitar: ")
		if err := c.QuitarDelCarrito(codigo); err != nil {
			mostrarError(err)
		} else {
			exito("Producto %s quitado del carrito.", strings.ToUpper(codigo))
		}
	}
	a.consola.Pausa()
}

// =====================================================================
// Compra y pedidos
// =====================================================================

// elegirMetodoPago pide al cliente la forma de pago y crea el objeto
// correspondiente. Las tres formas cumplen la interfaz pagos.MetodoPago,
// por eso la función puede devolver cualquiera de ellas.
func (a *Aplicacion) elegirMetodoPago() (pagos.MetodoPago, error) {
	fmt.Println("\n  Método de pago:  1. Tarjeta   2. Transferencia   3. Efectivo")
	switch a.consola.LeerEntero("Elija una opción: ") {
	case 1:
		numero := a.consola.LeerTexto("Número de tarjeta (16 dígitos): ")
		titular := a.consola.LeerTexto("Titular: ")
		return pagos.NuevaTarjeta(numero, titular)
	case 2:
		banco := a.consola.LeerTexto("Banco: ")
		referencia := a.consola.LeerTexto("Número de referencia: ")
		return pagos.NuevaTransferencia(banco, referencia)
	case 3:
		return pagos.Efectivo{}, nil
	default:
		return nil, errors.New("método de pago no válido")
	}
}

// confirmarCompra convierte el carrito en un pedido pagado.
// Si el pago es rechazado, permite intentar con otro método.
func (a *Aplicacion) confirmarCompra() {
	titulo("CONFIRMAR COMPRA")
	c, err := a.carritoDeSesion()
	if err != nil {
		mostrarError(err)
		return
	}
	if _, err := a.mostrarCarrito(c); err != nil {
		mostrarError(err)
		a.consola.Pausa()
		return
	}
	esSocio := a.membresias.EsSocioActivo(a.sesion.Cedula())
	if esSocio {
		fmt.Println("\n  Como socio activo tiene 10% de descuento en esta compra.")
	}
	if !a.consola.Confirmar("\n¿Confirmar la compra?") {
		fmt.Println("   Compra no realizada. El carrito se conserva.")
		return
	}

	// Se repite mientras el pago sea rechazado y el cliente quiera reintentar.
	for {
		metodo, err := a.elegirMetodoPago()
		if err != nil {
			mostrarError(err)
			if a.consola.Confirmar("¿Intentar de nuevo?") {
				continue
			}
			return
		}
		pedido, err := a.pedidos.ConfirmarPedido(c, metodo, esSocio)
		if err != nil {
			mostrarError(err)
			var rechazo pagos.ErrorPagoRechazado
			if errors.As(err, &rechazo) && a.consola.Confirmar("¿Desea pagar con otro método?") {
				continue
			}
			a.consola.Pausa()
			return
		}
		exito("Pedido %s confirmado.", pedido.ID())
		fmt.Printf("   Subtotal: $%.2f   Descuento: $%.2f   TOTAL PAGADO: $%.2f\n", pedido.Subtotal(), pedido.Descuento(), pedido.Total())
		fmt.Printf("   Comprobante: %s (%s)\n", pedido.Pago().ID(), pedido.Pago().Metodo())
		a.consola.Pausa()
		return
	}
}

// menuPedidos muestra el historial de pedidos y permite cancelar uno.
func (a *Aplicacion) menuPedidos() {
	titulo("MIS PEDIDOS")
	lista := a.pedidos.HistorialPedidos(a.sesion.Cedula())
	if len(lista) == 0 {
		fmt.Println("  Aún no tiene pedidos.")
		a.consola.Pausa()
		return
	}
	for _, p := range lista {
		fmt.Println(" ", p)
		for _, l := range p.Lineas() {
			fmt.Printf("      - %-28s x%-3d $%.2f\n", l.Producto().Nombre(), l.Cantidad(), l.Subtotal())
		}
		if p.Descuento() > 0 {
			fmt.Printf("      Descuento de socio: -$%.2f\n", p.Descuento())
		}
	}
	if a.consola.Confirmar("\n¿Desea cancelar un pedido? (solo pedidos aún no enviados)") {
		id := a.consola.LeerTexto("Número de pedido (ej. PED-0001): ")
		// Se verifica que el pedido sea del cliente antes de cancelarlo.
		pedido, err := a.pedidos.BuscarPedido(id)
		if err != nil {
			mostrarError(err)
		} else if pedido.Cedula() != a.sesion.Cedula() {
			fmt.Println("   [ERROR] Ese pedido no le pertenece.")
		} else if cancelado, err := a.pedidos.CancelarPedido(id); err != nil {
			mostrarError(err)
		} else {
			exito("Pedido %s cancelado. Se reembolsaron $%.2f y el stock fue repuesto.", cancelado.ID(), cancelado.Total())
		}
	}
	a.consola.Pausa()
}
