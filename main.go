// Sistema de gestión de e-commerce para un gimnasio (FitMarket).
//
// main.go solo arranca el programa: crea la aplicación (que a su vez crea
// los objetos de los 8 paquetes) y abre el menú principal en la terminal.
// Toda la lógica del negocio vive en los paquetes:
// usuarios, catalogo, suplementos, carrito, pagos, pedidos, suscripciones y soporte.
package main

import (
	"fmt"
	"os"
)

func main() {
	app, err := NuevaAplicacion()
	if err != nil {
		// Sin los objetos del sistema no se puede continuar: se informa y se termina.
		fmt.Println("No se pudo iniciar el sistema:", err)
		os.Exit(1)
	}
	app.Ejecutar()
}
