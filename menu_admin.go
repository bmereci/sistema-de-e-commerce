package main

import (
	"fmt"
	"strings"
)

// Este archivo contiene el panel de administración del gimnasio:
// agregar productos, cambiar precios, revisar vencimientos, actualizar
// el estado de los pedidos y responder a los clientes.

// menuAdministracion pide la clave de administración y muestra el panel.
func (a *Aplicacion) menuAdministracion() {
	if a.consola.LeerTexto("Clave de administración: ") != ClaveAdministrador {
		fmt.Println("   [ERROR] Clave incorrecta. Acceso denegado.")
		return
	}
	for {
		titulo("PANEL DE ADMINISTRACIÓN")
		fmt.Println("  1. Agregar artículo (ropa, calzado, accesorios)")
		fmt.Println("  2. Agregar suplemento")
		fmt.Println("  3. Actualizar precio de un artículo")
		fmt.Println("  4. Ver suplementos vencidos o por vencer")
		fmt.Println("  5. Ver pedidos y actualizar su estado")
		fmt.Println("  6. Ver y responder tickets de clientes")
		fmt.Println("  7. Ver clientes registrados")
		fmt.Println("  0. Volver al menú principal")

		switch a.consola.LeerEntero("Elija una opción: ") {
		case 1:
			a.ejecutarSeguro(a.adminAgregarArticulo)
		case 2:
			a.ejecutarSeguro(a.adminAgregarSuplemento)
		case 3:
			a.ejecutarSeguro(a.adminActualizarPrecio)
		case 4:
			a.mostrarSuplementos("SUPLEMENTOS VENCIDOS O QUE VENCEN EN 60 DÍAS", a.inventario.ProximosAVencer(60))
			a.consola.Pausa()
		case 5:
			a.ejecutarSeguro(a.adminPedidos)
		case 6:
			a.ejecutarSeguro(a.adminTickets)
		case 7:
			titulo("CLIENTES REGISTRADOS")
			for _, u := range a.registro.ListarUsuarios() {
				fmt.Println(" ", u)
			}
			a.consola.Pausa()
		case 0:
			return
		default:
			fmt.Println("   [ERROR] Opción no válida.")
		}
	}
}

// adminAgregarArticulo pide los datos y agrega un artículo al catálogo.
func (a *Aplicacion) adminAgregarArticulo() {
	titulo("NUEVO ARTÍCULO")
	codigo := a.consola.LeerTexto("Código (ej. R004): ")
	nombre := a.consola.LeerTexto("Nombre: ")
	categoria := a.consola.LeerTexto("Categoría (ropa, calzado, accesorios): ")
	precio := a.consola.LeerDecimal("Precio: $")
	cantidad := a.consola.LeerEntero("Stock inicial: ")

	nuevo, err := a.catalogo.AgregarProducto(codigo, nombre, categoria, precio, cantidad)
	if err != nil {
		mostrarError(err)
	} else {
		exito("Artículo agregado: %s", strings.TrimSpace(nuevo.String()))
	}
	a.consola.Pausa()
}

// adminAgregarSuplemento pide los datos y agrega un suplemento al inventario.
func (a *Aplicacion) adminAgregarSuplemento() {
	titulo("NUEVO SUPLEMENTO")
	codigo := a.consola.LeerTexto("Código (ej. S006): ")
	nombre := a.consola.LeerTexto("Nombre: ")
	tipo := a.consola.LeerTexto("Tipo (proteina, creatina, preentreno, vitaminas, aminoacidos): ")
	sabor := a.consola.LeerTexto("Sabor (Enter = natural): ")
	precio := a.consola.LeerDecimal("Precio: $")
	cantidad := a.consola.LeerEntero("Stock inicial: ")
	vence := a.consola.LeerTexto("Fecha de vencimiento (AAAA-MM-DD): ")

	nuevo, err := a.inventario.AgregarSuplemento(codigo, nombre, tipo, sabor, precio, cantidad, vence)
	if err != nil {
		mostrarError(err)
	} else {
		exito("Suplemento agregado: %s", strings.TrimSpace(nuevo.String()))
	}
	a.consola.Pausa()
}

// adminActualizarPrecio cambia el precio de un artículo del catálogo.
func (a *Aplicacion) adminActualizarPrecio() {
	titulo("ACTUALIZAR PRECIO")
	codigo := a.consola.LeerTexto("Código del artículo: ")
	precio := a.consola.LeerDecimal("Nuevo precio: $")
	if err := a.catalogo.ActualizarPrecio(codigo, precio); err != nil {
		mostrarError(err)
	} else {
		exito("Precio de %s actualizado a $%.2f.", strings.ToUpper(codigo), precio)
	}
	a.consola.Pausa()
}

// adminPedidos muestra todos los pedidos y permite cambiar su estado.
func (a *Aplicacion) adminPedidos() {
	titulo("PEDIDOS")
	lista := a.pedidos.ListarPedidos()
	if len(lista) == 0 {
		fmt.Println("  Todavía no hay pedidos.")
		a.consola.Pausa()
		return
	}
	for _, p := range lista {
		fmt.Printf("  %s  cliente %s\n", p, p.Cedula())
	}
	if a.consola.Confirmar("\n¿Desea actualizar el estado de un pedido?") {
		id := a.consola.LeerTexto("Número de pedido: ")
		estado := a.consola.LeerTexto("Nuevo estado (enviado / entregado): ")
		if err := a.pedidos.ActualizarEstado(id, estado); err != nil {
			mostrarError(err)
		} else {
			exito("Pedido %s ahora está %s.", strings.ToUpper(id), strings.ToLower(estado))
		}
	}
	a.consola.Pausa()
}

// adminTickets lista los tickets por estado y permite responderlos o cerrarlos.
func (a *Aplicacion) adminTickets() {
	titulo("TICKETS DE CLIENTES")
	estado := a.consola.LeerTexto("Filtrar por estado (abierto, respondido, cerrado; Enter = todos): ")
	lista, err := a.mesa.ListarPorEstado(estado)
	if err != nil {
		mostrarError(err)
		a.consola.Pausa()
		return
	}
	if len(lista) == 0 {
		fmt.Println("  No hay tickets con ese filtro.")
		a.consola.Pausa()
		return
	}
	for _, t := range lista {
		fmt.Printf("  %s\n      Cliente: %s\n", t, t.Cedula())
	}
	fmt.Println("\n  1. Responder un ticket   2. Cerrar un ticket   0. Volver")
	switch a.consola.LeerEntero("Elija una opción: ") {
	case 1:
		id := a.consola.LeerTexto("Número de ticket: ")
		respuesta := a.consola.LeerTexto("Respuesta: ")
		if err := a.mesa.ResponderTicket(id, respuesta); err != nil {
			mostrarError(err)
		} else {
			exito("Ticket %s respondido.", strings.ToUpper(id))
		}
	case 2:
		id := a.consola.LeerTexto("Número de ticket: ")
		if err := a.mesa.CerrarTicket(id); err != nil {
			mostrarError(err)
		} else {
			exito("Ticket %s cerrado.", strings.ToUpper(id))
		}
	}
	a.consola.Pausa()
}
