// FitMarket: sistema de gestión e-commerce para un gimnasio.
//
// main crea los objetos del sistema, carga datos de ejemplo y arranca el
// servidor web. Al ejecutarlo:
//
//	go run .              → http://localhost:8080
//	go run . -puerto 9090 → http://localhost:9090
//
// La interfaz web queda en la raíz (/) y los 35 servicios REST bajo /api/.
package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"fitmarket/catalogo"
	"fitmarket/pagos"
	"fitmarket/pedidos"
	"fitmarket/soporte"
	"fitmarket/suplementos"
	"fitmarket/suscripciones"
	"fitmarket/usuarios"
)

func main() {
	puerto := flag.Int("puerto", 8080, "puerto en el que escucha el servidor")
	flag.Parse()

	// Objetos de los 8 paquetes del sistema.
	registro := usuarios.NuevoRegistro()
	tienda := catalogo.NuevoCatalogo()
	inventario := suplementos.NuevoInventario()
	procesador := pagos.NuevoProcesador()
	mesa := soporte.NuevaMesaAyuda()

	membresias, err := suscripciones.NuevoGestor(procesador)
	if err != nil {
		fmt.Println("No se pudo crear el gestor de suscripciones:", err)
		os.Exit(1)
	}
	// El gestor de pedidos consulta las membresías para aplicar el descuento de socio.
	gestorPedidos, err := pedidos.NuevoGestorPedidos(procesador, membresias)
	if err != nil {
		fmt.Println("No se pudo crear el gestor de pedidos:", err)
		os.Exit(1)
	}

	// Sin datos de ejemplo la aplicación arranca vacía; si fallan, se detiene
	// porque significa que alguna validación de las clases cambió.
	if err := cargarDatosDemo(registro, tienda, inventario); err != nil {
		fmt.Println("No se pudieron cargar los datos de ejemplo:", err)
		os.Exit(1)
	}

	srv, err := NuevoServidor(Componentes{
		Registro: registro, Catalogo: tienda, Inventario: inventario, Pagos: procesador,
		Membresias: membresias, Pedidos: gestorPedidos, Soporte: mesa,
	})
	if err != nil {
		fmt.Println("No se pudo crear el servidor:", err)
		os.Exit(1)
	}
	manejador, err := srv.Handler()
	if err != nil {
		fmt.Println("No se pudo preparar la interfaz web:", err)
		os.Exit(1)
	}

	// Los tiempos máximos evitan que una conexión lenta quede abierta para siempre.
	servidorHTTP := &http.Server{
		Addr:              fmt.Sprintf(":%d", *puerto),
		Handler:           manejador,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
	}

	fmt.Println("=== FitMarket - Tienda y membresías del gimnasio ===")
	fmt.Printf("Productos: %d artículos y %d suplementos | Usuario de prueba: ana@correo.com / clave123\n",
		tienda.Cantidad(), inventario.Cantidad())
	fmt.Printf("Aplicación web:  http://localhost:%d\n", *puerto)
	fmt.Printf("Servicios REST:  http://localhost:%d/api/...\n", *puerto)
	fmt.Println("Presione Ctrl+C para detener el servidor.")

	// ListenAndServe solo regresa con un error; ErrServerClosed indica un cierre normal.
	if err := servidorHTTP.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		fmt.Println("El servidor se detuvo por un error:", err)
		fmt.Println("Si el puerto está ocupado, pruebe con: go run . -puerto 9090")
		os.Exit(1)
	}
	log.Println("Servidor detenido")
}
