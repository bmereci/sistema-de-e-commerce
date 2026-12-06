package main

import (
	"fmt"
	"strings"

	"sistema-de-e-commerce/soporte"
	"sistema-de-e-commerce/suscripciones"
)

// Este archivo contiene las opciones del cliente que no son de la tienda:
// membresía, atención al cliente y datos de su cuenta.

// =====================================================================
// Membresía
// =====================================================================

// menuMembresia muestra la suscripción del cliente y sus acciones.
func (a *Aplicacion) menuMembresia() {
	titulo("MI MEMBRESÍA")
	cedula := a.sesion.Cedula()

	suscripcion, err := a.membresias.BuscarSuscripcion(cedula)
	if err != nil {
		// No tener suscripción no es una falla: se informa y se ofrecen los planes.
		fmt.Println("  Aún no tiene membresía.")
	} else {
		fmt.Println(" ", suscripcion)
	}

	fmt.Println("\n  Planes disponibles:")
	for i, plan := range suscripciones.PlanesDisponibles() {
		fmt.Printf("   %d. %-8s $%7.2f  (%d %s)\n", i+1, plan.Nombre(), plan.Precio(), plan.DuracionMeses(), mesOMeses(plan.DuracionMeses()))
	}

	fmt.Println("\n  1. Suscribirme   2. Renovar   3. Cambiar de plan   4. Cancelar membresía   0. Volver")
	switch a.consola.LeerEntero("Elija una opción: ") {
	case 1:
		a.suscribir()
	case 2:
		metodo, err := a.elegirMetodoPago()
		if err != nil {
			mostrarError(err)
			break
		}
		pago, err := a.membresias.RenovarSuscripcion(cedula, metodo)
		if err != nil {
			mostrarError(err)
			break
		}
		exito("Membresía renovada. Comprobante %s por $%.2f.", pago.ID(), pago.Monto())
	case 3:
		plan, err := suscripciones.PlanPorNombre(a.consola.LeerTexto("Nuevo plan (mensual / anual): "))
		if err != nil {
			mostrarError(err)
			break
		}
		if err := a.membresias.CambiarPlan(cedula, plan); err != nil {
			mostrarError(err)
			break
		}
		exito("Plan cambiado a %s. Se aplicará en la próxima renovación.", plan.Nombre())
	case 4:
		if !a.consola.Confirmar("¿Seguro que desea cancelar su membresía?") {
			break
		}
		if err := a.membresias.CancelarSuscripcion(cedula); err != nil {
			mostrarError(err)
			break
		}
		exito("Membresía cancelada.")
	case 0:
		return
	default:
		fmt.Println("   [ERROR] Opción no válida.")
	}
	a.consola.Pausa()
}

// suscribir pide el plan y el método de pago, y crea la membresía.
func (a *Aplicacion) suscribir() {
	plan, err := suscripciones.PlanPorNombre(a.consola.LeerTexto("Plan (mensual / anual): "))
	if err != nil {
		mostrarError(err)
		return
	}
	metodo, err := a.elegirMetodoPago()
	if err != nil {
		mostrarError(err)
		return
	}
	nueva, pago, err := a.membresias.Suscribir(a.sesion.Cedula(), plan, metodo)
	if err != nil {
		mostrarError(err)
		return
	}
	exito("¡Ya es socio! Comprobante %s por $%.2f.", pago.ID(), pago.Monto())
	fmt.Println("  ", nueva)
	fmt.Println("   Desde ahora tiene 10% de descuento en la tienda.")
}

// mesOMeses devuelve "mes" o "meses" según la cantidad.
func mesOMeses(n int) string {
	if n == 1 {
		return "mes"
	}
	return "meses"
}

// =====================================================================
// Atención al cliente
// =====================================================================

// menuSoporte permite crear un ticket o ver los tickets enviados.
func (a *Aplicacion) menuSoporte() {
	titulo("ATENCIÓN AL CLIENTE")
	fmt.Println("  1. Enviar consulta, sugerencia, queja o reclamo   2. Ver mis tickets")
	switch a.consola.LeerEntero("Elija una opción: ") {
	case 1:
		tipo := a.consola.LeerTexto("Tipo (" + strings.Join(soporte.TiposValidos, ", ") + "): ")
		mensaje := a.consola.LeerTexto("Describa su caso: ")
		ticket, err := a.mesa.CrearTicket(a.sesion.Cedula(), tipo, mensaje)
		if err != nil {
			mostrarError(err)
			break
		}
		exito("Ticket %s registrado. El personal le responderá pronto.", ticket.ID())
	case 2:
		lista := a.mesa.TicketsDeUsuario(a.sesion.Cedula())
		if len(lista) == 0 {
			fmt.Println("  No ha enviado tickets.")
		}
		for _, t := range lista {
			fmt.Println(" ", t)
		}
	default:
		fmt.Println("   [ERROR] Opción no válida.")
	}
	a.consola.Pausa()
}

// =====================================================================
// Mi cuenta
// =====================================================================

// menuCuenta muestra los datos del cliente y permite cambiarlos.
func (a *Aplicacion) menuCuenta() {
	titulo("MI CUENTA")
	fmt.Println(" ", a.sesion) // usa el método String() de Usuario
	fmt.Println("\n  1. Cambiar nombre   2. Cambiar correo   3. Cambiar clave   4. Historial de pagos   0. Volver")
	switch a.consola.LeerEntero("Elija una opción: ") {
	case 1:
		// Se llama directamente al setter: si el nombre no es válido, no cambia.
		if err := a.sesion.SetNombre(a.consola.LeerTexto("Nuevo nombre: ")); err != nil {
			mostrarError(err)
			break
		}
		exito("Nombre actualizado: %s", a.sesion.Nombre())
	case 2:
		// Se usa el Registro porque además debe revisar que el correo no sea de otro cliente.
		if err := a.registro.ActualizarCorreo(a.sesion.Cedula(), a.consola.LeerTexto("Nuevo correo: ")); err != nil {
			mostrarError(err)
			break
		}
		exito("Correo actualizado: %s", a.sesion.Correo())
	case 3:
		actual := a.consola.LeerTexto("Clave actual: ")
		nueva := a.consola.LeerTexto("Clave nueva: ")
		if err := a.sesion.SetClave(actual, nueva); err != nil {
			mostrarError(err)
			break
		}
		exito("Clave actualizada.")
	case 4:
		pagosCliente := a.caja.PagosDeUsuario(a.sesion.Cedula())
		if len(pagosCliente) == 0 {
			fmt.Println("  Aún no tiene pagos.")
		}
		for _, p := range pagosCliente {
			fmt.Println(" ", p)
		}
	case 0:
		return
	default:
		fmt.Println("   [ERROR] Opción no válida.")
	}
	a.consola.Pausa()
}
