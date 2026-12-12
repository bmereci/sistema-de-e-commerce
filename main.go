// Sistema de gestión de e-commerce para un gimnasio (FitMarket).
//
// main.go solo arranca el programa en uno de sus tres modos:
//
//	go run .                    → aplicación en la terminal (Etapa 1)
//	go run . -web               → sitio web + servicios REST en http://localhost:8080
//	go run . -simular           → simulador de compras simultáneas contra el servidor web
//
// Toda la lógica del negocio vive en los 8 paquetes: usuarios, catalogo,
// suplementos, carrito, pagos, pedidos, suscripciones y soporte.
package main

import (
	"flag"
	"fmt"
	"os"
	"time"
)

func main() {
	// flag lee las opciones escritas después de "go run ." o del ejecutable.
	web := flag.Bool("web", false, "inicia el sitio web y los servicios REST")
	puerto := flag.Int("puerto", 8080, "puerto del servidor web")
	latencia := flag.Duration("latencia", 50*time.Millisecond, "tiempo simulado de validación bancaria de cada compra")
	simular := flag.Bool("simular", false, "simula compras simultáneas contra el servidor web")
	clientes := flag.Int("clientes", 20, "número de compradores en la simulación")
	producto := flag.String("producto", "A001", "código del artículo que se intenta comprar")
	flag.Parse()

	if *simular {
		url := fmt.Sprintf("http://localhost:%d", *puerto)
		if err := SimularCompras(url, *clientes, *producto); err != nil {
			fmt.Println("La simulación falló:", err)
			os.Exit(1)
		}
		return
	}

	app, err := NuevaAplicacion()
	if err != nil {
		// Sin los objetos del sistema no se puede continuar: se informa y se termina.
		fmt.Println("No se pudo iniciar el sistema:", err)
		os.Exit(1)
	}

	if *web {
		if err := IniciarServidorWeb(app, *puerto, *latencia); err != nil {
			fmt.Println("Error del servidor web:", err)
			os.Exit(1)
		}
		return
	}
	app.Ejecutar()
}
