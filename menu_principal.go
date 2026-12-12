package main

import (
	"fmt"
	"strings"
)

// Ejecutar muestra el menú principal hasta que el usuario elija salir.
// Si hay un cliente con sesión iniciada, muestra el menú del cliente.
func (a *Aplicacion) Ejecutar() {
	fmt.Println(strings.Repeat("*", 64))
	fmt.Println("   FITMARKET - Tienda y membresías del gimnasio")
	fmt.Println("   Cliente de prueba: prueba1@correo.com / clave123")
	fmt.Println("   Clave de administración: " + ClaveAdministrador)
	fmt.Println(strings.Repeat("*", 64))

	for {
		if a.sesion != nil {
			a.menuCliente() // regresa cuando el cliente cierra sesión
			continue
		}

		titulo("MENÚ PRINCIPAL")
		fmt.Println("  1. Registrarme")
		fmt.Println("  2. Iniciar sesión")
		fmt.Println("  3. Ver productos (sin comprar)")
		fmt.Println("  4. Panel de administración")
		fmt.Println("  0. Salir")

		switch a.consola.LeerEntero("Elija una opción: ") {
		case 1:
			a.ejecutarSeguro(a.registrarse)
		case 2:
			a.ejecutarSeguro(a.iniciarSesion)
		case 3:
			a.ejecutarSeguro(a.verTodosLosProductos)
		case 4:
			a.ejecutarSeguro(a.menuAdministracion)
		case 0:
			fmt.Println("\nGracias por usar FitMarket. ¡Hasta pronto!")
			return
		default:
			fmt.Println("   [ERROR] Opción no válida.")
		}
	}
}

// ejecutarSeguro ejecuta una opción del menú protegida con recover.
// Si dentro de la opción ocurre un panic (un error grave e inesperado),
// defer + recover lo atrapan, se muestra un mensaje y el programa sigue
// funcionando en lugar de cerrarse.
func (a *Aplicacion) ejecutarSeguro(accion func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("   [ERROR GRAVE] La operación se detuvo:", r)
			fmt.Println("   El sistema sigue funcionando; puede intentarlo de nuevo.")
		}
	}()
	accion()
}

// registrarse pide los datos del cliente y crea su cuenta.
// Si un dato no es válido, mostrarError explica cuál campo falló.
func (a *Aplicacion) registrarse() {
	titulo("REGISTRO DE CLIENTE")
	cedula := a.consola.LeerTexto("Cédula (10 dígitos): ")
	nombre := a.consola.LeerTexto("Nombre completo: ")
	correo := a.consola.LeerTexto("Correo: ")
	clave := a.consola.LeerTexto("Clave (mínimo 6 caracteres): ")

	nuevo, err := a.registro.RegistrarUsuario(cedula, nombre, correo, clave)
	if err != nil {
		mostrarError(err)
		a.consola.Pausa()
		return
	}
	exito("Cuenta creada: %s", nuevo)
	a.sesion = nuevo // se inicia sesión automáticamente
	exito("Sesión iniciada. ¡Bienvenido/a, %s!", nuevo.Nombre())
}

// iniciarSesion pide correo y clave. Se permiten 3 intentos.
func (a *Aplicacion) iniciarSesion() {
	titulo("INICIAR SESIÓN")
	for intento := 1; intento <= 3; intento++ {
		correo := a.consola.LeerTexto("Correo: ")
		clave := a.consola.LeerTexto("Clave: ")
		usuario, err := a.registro.IniciarSesion(correo, clave)
		if err != nil {
			mostrarError(err)
			fmt.Printf("   Intento %d de 3.\n", intento)
			continue
		}
		a.sesion = usuario
		exito("¡Bienvenido/a, %s!", usuario.Nombre())
		return
	}
	fmt.Println("   Se agotaron los intentos. Volviendo al menú principal.")
}

// verTodosLosProductos muestra artículos y suplementos.
func (a *Aplicacion) verTodosLosProductos() {
	a.mostrarArticulos("ROPA, CALZADO Y ACCESORIOS", a.catalogo.ListarProductos())
	a.mostrarSuplementos("SUPLEMENTOS", a.inventario.ListarSuplementos())
	a.consola.Pausa()
}

// menuCliente es el menú de un cliente con sesión iniciada.
func (a *Aplicacion) menuCliente() {
	for a.sesion != nil {
		socio := ""
		if a.membresias.EsSocioActivo(a.sesion.Cedula()) {
			socio = "  (socio activo: 10% de descuento)"
		}
		titulo("MENÚ DEL CLIENTE - " + a.sesion.Nombre() + socio)
		fmt.Println("  1. Ver ropa, calzado y accesorios")
		fmt.Println("  2. Ver suplementos")
		fmt.Println("  3. Agregar producto al carrito")
		fmt.Println("  4. Ver mi carrito / quitar productos")
		fmt.Println("  5. Confirmar compra")
		fmt.Println("  6. Mis pedidos")
		fmt.Println("  7. Mi membresía")
		fmt.Println("  8. Atención al cliente")
		fmt.Println("  9. Mi cuenta y mis pagos")
		fmt.Println("  0. Cerrar sesión")

		switch a.consola.LeerEntero("Elija una opción: ") {
		case 1:
			a.ejecutarSeguro(a.menuArticulos)
		case 2:
			a.ejecutarSeguro(a.menuSuplementos)
		case 3:
			a.ejecutarSeguro(a.agregarAlCarrito)
		case 4:
			a.ejecutarSeguro(a.verCarrito)
		case 5:
			a.ejecutarSeguro(a.confirmarCompra)
		case 6:
			a.ejecutarSeguro(a.menuPedidos)
		case 7:
			a.ejecutarSeguro(a.menuMembresia)
		case 8:
			a.ejecutarSeguro(a.menuSoporte)
		case 9:
			a.ejecutarSeguro(a.menuCuenta)
		case 0:
			exito("Sesión cerrada. ¡Hasta pronto, %s!", a.sesion.Nombre())
			a.sesion = nil
		default:
			fmt.Println("   [ERROR] Opción no válida.")
		}
	}
}
