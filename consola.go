package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"sistema-de-e-commerce/catalogo"
	"sistema-de-e-commerce/pagos"
	"sistema-de-e-commerce/usuarios"
)

// Consola agrupa todo lo necesario para leer datos desde la terminal.
// Se usa bufio.Reader en lugar de fmt.Scan porque lee la línea completa,
// incluso si tiene espacios (por ejemplo "Bryan Mereci").
type Consola struct {
	lector *bufio.Reader
}

// NuevaConsola crea una consola que lee desde la entrada indicada
// (normalmente os.Stdin, el teclado).
func NuevaConsola(entrada io.Reader) *Consola {
	return &Consola{lector: bufio.NewReader(entrada)}
}

// LeerTexto muestra un mensaje y devuelve lo que escriba el usuario, sin
// espacios a los lados. Si la entrada se cierra (Ctrl+D / Ctrl+Z) o falla,
// no se ignora el error: se avisa y el programa termina de forma ordenada.
func (c *Consola) LeerTexto(mensaje string) string {
	fmt.Print(mensaje)
	linea, err := c.lector.ReadString('\n') // lee hasta que el usuario presiona Enter
	if err != nil {
		if errors.Is(err, io.EOF) && strings.TrimSpace(linea) != "" {
			return strings.TrimSpace(linea) // última línea sin Enter: se acepta
		}
		if errors.Is(err, io.EOF) {
			fmt.Println("\nSe cerró la entrada de datos. ¡Hasta pronto!")
			os.Exit(0)
		}
		fmt.Println("\nNo se pudo leer la entrada:", err)
		os.Exit(1)
	}
	return strings.TrimSpace(linea)
}

// LeerEntero pide un número entero y vuelve a preguntar hasta recibir uno
// válido. strconv.Atoi devuelve un error si el texto no es un número;
// ese error se muestra al usuario en lugar de ignorarse.
func (c *Consola) LeerEntero(mensaje string) int {
	for {
		texto := c.LeerTexto(mensaje)
		numero, err := strconv.Atoi(texto)
		if err != nil {
			fmt.Printf("   [ERROR] %q no es un número entero. Intente de nuevo.\n", texto)
			continue
		}
		return numero
	}
}

// LeerDecimal pide un número con decimales (acepta coma o punto).
func (c *Consola) LeerDecimal(mensaje string) float64 {
	for {
		texto := strings.ReplaceAll(c.LeerTexto(mensaje), ",", ".")
		numero, err := strconv.ParseFloat(texto, 64)
		if err != nil {
			fmt.Printf("   [ERROR] %q no es un número válido. Use por ejemplo 25.50\n", texto)
			continue
		}
		return numero
	}
}

// Confirmar hace una pregunta de sí o no.
func (c *Consola) Confirmar(pregunta string) bool {
	respuesta := strings.ToLower(c.LeerTexto(pregunta + " (s/n): "))
	return respuesta == "s" || respuesta == "si" || respuesta == "sí"
}

// Pausa espera a que el usuario presione Enter antes de volver al menú.
func (c *Consola) Pausa() {
	c.LeerTexto("\nPresione Enter para continuar...")
}

// =====================================================================
// Funciones para mostrar información
// =====================================================================

// titulo imprime un encabezado de sección.
func titulo(texto string) {
	linea := strings.Repeat("=", 64)
	fmt.Printf("\n%s\n  %s\n%s\n", linea, texto, linea)
}

// exito imprime un mensaje de operación correcta.
func exito(formato string, datos ...any) {
	fmt.Printf("   [OK] "+formato+"\n", datos...)
}

// mostrarError imprime un error de forma clara. Usa errors.As para
// reconocer los tipos de error propios de los paquetes y agregar una
// sugerencia según el caso (verificación del tipo de error en ejecución).
// errors.As funciona aunque el error venga envuelto con fmt.Errorf("%w").
func mostrarError(err error) {
	fmt.Println("   [ERROR]", err)

	var errValidacion usuarios.ErrorValidacion
	var errStock catalogo.ErrorStock
	var errRechazo pagos.ErrorPagoRechazado
	switch {
	case errors.As(err, &errValidacion):
		fmt.Printf("   Revise el campo «%s» e intente de nuevo.\n", errValidacion.Campo)
	case errors.As(err, &errStock):
		fmt.Printf("   Puede llevar como máximo %d unidad(es).\n", errStock.Disponible)
	case errors.As(err, &errRechazo):
		fmt.Println("   Intente con otro método de pago.")
	}
}
