package main

// =====================================================================
// SIMULADOR DE COMPRAS SIMULTÁNEAS (cliente HTTP concurrente)
// =====================================================================
//
// Demuestra la concurrencia desde el lado del CLIENTE: lanza N goroutines
// que, a la misma vez, intentan comprar una unidad del mismo producto en
// el servidor web usando http.Client.
//
// Si el producto tiene 5 unidades y llegan 20 compradores, solo 5 deben
// lograrlo y los otros 15 deben recibir "409 Conflict" (sin stock). Si el
// servidor no protegiera los datos con su candado, podrían venderse más
// unidades de las que existen (condición de carrera).
//
// Uso (con el servidor encendido en otra terminal):
//     go run . -simular -clientes 20 -producto A001

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"sync"
	"time"
)

// resultadoCompra es lo que cada goroutine compradora informa por el canal.
type resultadoCompra struct {
	Comprador int
	Estado    int    // código HTTP de la confirmación del pedido
	Detalle   string // id del pedido o mensaje de error
	Duracion  time.Duration
}

// ClienteAPI envuelve un http.Client para hablar con el servidor en JSON.
type ClienteAPI struct {
	base string
	http *http.Client
}

// NuevoClienteAPI crea un cliente con tiempo límite para cada petición.
func NuevoClienteAPI(base string) *ClienteAPI {
	return &ClienteAPI{base: base, http: &http.Client{Timeout: 10 * time.Second}}
}

// Enviar serializa cuerpo a JSON, hace la petición y deserializa la
// respuesta en destino (si destino no es nil). Devuelve el código HTTP.
func (c *ClienteAPI) Enviar(metodo, ruta string, cuerpo, destino any) (int, error) {
	var lector io.Reader
	if cuerpo != nil {
		datos, err := json.Marshal(cuerpo)
		if err != nil {
			return 0, fmt.Errorf("no se pudo serializar la solicitud: %w", err)
		}
		lector = bytes.NewReader(datos)
	}
	peticion, err := http.NewRequest(metodo, c.base+ruta, lector)
	if err != nil {
		return 0, err
	}
	peticion.Header.Set("Content-Type", "application/json")
	respuesta, err := c.http.Do(peticion)
	if err != nil {
		return 0, fmt.Errorf("no hay conexión con el servidor: %w", err)
	}
	defer respuesta.Body.Close()
	contenido, err := io.ReadAll(respuesta.Body)
	if err != nil {
		return respuesta.StatusCode, err
	}
	if destino != nil {
		if err := json.Unmarshal(contenido, destino); err != nil {
			return respuesta.StatusCode, fmt.Errorf("respuesta no es JSON: %w", err)
		}
	}
	return respuesta.StatusCode, nil
}

// SimularCompras ejecuta la simulación y muestra el resumen en la terminal.
func SimularCompras(base string, clientes int, codigo string) error {
	if clientes < 1 {
		return fmt.Errorf("el número de clientes debe ser mayor que cero")
	}
	api := NuevoClienteAPI(base)

	// 1. Stock inicial del producto.
	var articulo articuloJSON
	estado, err := api.Enviar(http.MethodGet, "/api/articulos/"+codigo, nil, &articulo)
	if err != nil {
		return err
	}
	if estado != http.StatusOK {
		return fmt.Errorf("el artículo %s no existe (HTTP %d)", codigo, estado)
	}
	fmt.Printf("Producto %s — %s: %d unidades disponibles\n", articulo.Codigo, articulo.Nombre, articulo.Stock)

	// 2. Registrar los clientes de prueba y dejar el producto en su carrito.
	//    (Se hace antes para que la carrera ocurra solo al confirmar.)
	semilla := time.Now().UnixNano() % 1_000_000
	cedulas := make([]string, clientes)
	for i := range cedulas {
		cedulas[i] = fmt.Sprintf("09%02d%06d", i%100, (semilla+int64(i))%1_000_000)
		alta := solicitudRegistro{Cedula: cedulas[i], Nombre: fmt.Sprintf("Comprador %d", i+1),
			Correo: fmt.Sprintf("comprador%d.%s@prueba.com", i+1, cedulas[i]), Clave: "clave123"}
		if estado, err := api.Enviar(http.MethodPost, "/api/usuarios", alta, nil); err != nil || estado != http.StatusCreated {
			return fmt.Errorf("no se pudo registrar al comprador %d (HTTP %d): %v", i+1, estado, err)
		}
		item := map[string]any{"codigo": codigo, "cantidad": 1}
		if estado, err := api.Enviar(http.MethodPost, "/api/usuarios/"+cedulas[i]+"/carrito", item, nil); err != nil || estado != http.StatusOK {
			return fmt.Errorf("el comprador %d no pudo agregar al carrito (HTTP %d): %v", i+1, estado, err)
		}
	}
	fmt.Printf("%d clientes listos. Confirmando todas las compras A LA VEZ...\n\n", clientes)

	// 3. Lanzar las compras simultáneas.
	//    "salida" es un canal que funciona como pistola de largada: todas las
	//    goroutines esperan en <-salida y arrancan juntas cuando se cierra.
	salida := make(chan struct{})
	resultados := make(chan resultadoCompra, clientes)
	var grupo sync.WaitGroup
	pago := map[string]any{"metodo_pago": metodoPagoJSON{Tipo: "efectivo"}}

	for i, cedula := range cedulas {
		grupo.Add(1)
		go func(numero int, cedula string) {
			defer grupo.Done()
			<-salida // espera la señal de inicio
			inicio := time.Now()
			// La respuesta puede ser un pedido (201) o {"error": "..."}: este
			// tipo anónimo incrusta ambos formatos y json.Unmarshal llena el que venga.
			var respuesta struct {
				pedidoJSON
				respuestaError
			}
			estado, err := api.Enviar(http.MethodPost, "/api/usuarios/"+cedula+"/pedidos", pago, &respuesta)
			r := resultadoCompra{Comprador: numero, Estado: estado, Duracion: time.Since(inicio)}
			switch {
			case err != nil:
				r.Detalle = err.Error()
			case estado == http.StatusCreated:
				r.Detalle = respuesta.ID
			default:
				r.Detalle = respuesta.Error
			}
			resultados <- r
		}(i+1, cedula)
	}

	inicio := time.Now()
	close(salida) // ¡arrancan todas!
	grupo.Wait()
	close(resultados)
	total := time.Since(inicio)

	// 4. Resumen.
	lista := []resultadoCompra{}
	for r := range resultados {
		lista = append(lista, r)
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].Comprador < lista[j].Comprador })
	exitosas, rechazadas := 0, 0
	for _, r := range lista {
		marca := "✗"
		if r.Estado == http.StatusCreated {
			marca = "✓"
			exitosas++
		} else {
			rechazadas++
		}
		fmt.Printf("  %s Comprador %2d  HTTP %d  %-9v %s\n", marca, r.Comprador, r.Estado, r.Duracion.Round(time.Microsecond), r.Detalle)
	}

	estado, err = api.Enviar(http.MethodGet, "/api/articulos/"+codigo, nil, &articulo)
	if err != nil {
		return err
	}
	fmt.Printf("\nCompras exitosas: %d | Rechazadas: %d | Stock final: %d | Tiempo total: %v\n",
		exitosas, rechazadas, articulo.Stock, total.Round(time.Millisecond))
	if articulo.Stock < 0 {
		return fmt.Errorf("ERROR DE CONCURRENCIA: el stock quedó negativo")
	}
	fmt.Println("Resultado coherente: nunca se vendieron más unidades de las disponibles.")
	return nil
}
