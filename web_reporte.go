package main

// =====================================================================
// REPORTE CONCURRENTE DE ADMINISTRACIÓN
// =====================================================================
//
// GET /api/admin/reporte arma un resumen del negocio con cinco secciones
// (ventas, inventario, suplementos, membresías, soporte). Cada sección
// se calcula en su propia GOROUTINE:
//
//   - sync.WaitGroup espera a que terminen todas.
//   - Un CANAL recoge los resultados: cada goroutine envía su sección.
//   - select con time.After pone un tiempo límite: si el cálculo tardara
//     demasiado, se responde con lo que se haya recibido.
//
// El manejador se ejecuta con el candado de LECTURA tomado (ver Rutas),
// por eso las goroutines pueden leer los objetos sin que nadie los
// modifique mientras tanto; ninguna de ellas escribe.

import (
	"net/http"
	"sync"
	"time"

	"sistema-de-e-commerce/pedidos"
	"sistema-de-e-commerce/soporte"
)

// tiempoLimiteReporte es el máximo que se espera por todas las secciones.
const tiempoLimiteReporte = 2 * time.Second

// seccionReporte es lo que cada goroutine envía por el canal.
type seccionReporte struct {
	Nombre string         `json:"nombre"`
	Datos  map[string]any `json:"datos"`
	Tiempo string         `json:"tiempo"` // cuánto tardó la goroutine
}

// reporteJSON es la respuesta completa del servicio.
type reporteJSON struct {
	Secciones   []seccionReporte `json:"secciones"`
	Goroutines  int              `json:"goroutines_usadas"`
	TiempoTotal string           `json:"tiempo_total"`
	Completo    bool             `json:"completo"`
}

// reporte — GET /api/admin/reporte
func (s *Servidor) reporte(w http.ResponseWriter, r *http.Request) {
	inicio := time.Now()

	// Cada tarea es una función que calcula una sección.
	tareas := map[string]func() map[string]any{
		"ventas":      s.seccionVentas,
		"inventario":  s.seccionInventario,
		"suplementos": s.seccionSuplementos,
		"membresias":  s.seccionMembresias,
		"soporte":     s.seccionSoporte,
	}

	// Canal con buffer: cada goroutine puede dejar su resultado sin esperar
	// a que alguien lo lea, así ninguna queda bloqueada.
	resultados := make(chan seccionReporte, len(tareas))
	var grupo sync.WaitGroup

	for nombre, tarea := range tareas {
		grupo.Add(1)
		go func(nombre string, tarea func() map[string]any) {
			defer grupo.Done() // avisa al WaitGroup al terminar, pase lo que pase
			t := time.Now()
			datos := tarea()
			resultados <- seccionReporte{Nombre: nombre, Datos: datos, Tiempo: time.Since(t).String()}
		}(nombre, tarea)
	}

	// Una goroutine más espera al grupo y cierra el canal: así el bucle de
	// abajo sabe cuándo ya no llegarán más resultados.
	go func() {
		grupo.Wait()
		close(resultados)
	}()

	respuesta := reporteJSON{Secciones: []seccionReporte{}, Goroutines: len(tareas)}
	limite := time.After(tiempoLimiteReporte)
recoger:
	for {
		select {
		case seccion, abierto := <-resultados:
			if !abierto { // canal cerrado: llegaron todas las secciones
				respuesta.Completo = true
				break recoger
			}
			respuesta.Secciones = append(respuesta.Secciones, seccion)
		case <-limite:
			break recoger // se responde con lo recibido hasta ahora
		}
	}
	respuesta.TiempoTotal = time.Since(inicio).String()
	escribirJSON(w, http.StatusOK, respuesta)
}

// seccionVentas: pedidos por estado y dinero cobrado en la caja.
func (s *Servidor) seccionVentas() map[string]any {
	porEstado := map[string]int{}
	vendido := 0.0
	for _, p := range s.app.pedidos.ListarPedidos() {
		porEstado[p.Estado()]++
		if p.Estado() != pedidos.EstadoCancelado {
			vendido += p.Total()
		}
	}
	cobrado, pagosValidos := s.app.caja.TotalCobrado()
	return map[string]any{"pedidos_por_estado": porEstado, "total_vendido": vendido,
		"total_cobrado_en_caja": cobrado, "pagos_validos": pagosValidos}
}

// seccionInventario: artículos, unidades y artículos con poco stock.
func (s *Servidor) seccionInventario() map[string]any {
	articulos := s.app.catalogo.ListarProductos()
	unidades, valor := 0, 0.0
	pocoStock := []string{}
	for _, a := range articulos {
		unidades += a.Stock()
		valor += a.Precio() * float64(a.Stock())
		if a.Stock() <= 5 {
			pocoStock = append(pocoStock, a.Codigo()+" "+a.Nombre())
		}
	}
	return map[string]any{"articulos": len(articulos), "unidades": unidades,
		"valor_inventario": valor, "poco_stock": pocoStock}
}

// seccionSuplementos: suplementos vencidos y próximos a vencer.
func (s *Servidor) seccionSuplementos() map[string]any {
	vencidos := []string{}
	for _, sup := range s.app.inventario.ListarSuplementos() {
		if sup.EstaVencido() {
			vencidos = append(vencidos, sup.Codigo()+" "+sup.Nombre())
		}
	}
	return map[string]any{"suplementos": len(s.app.inventario.ListarSuplementos()),
		"vencidos": vencidos, "vencen_en_60_dias": len(s.app.inventario.ProximosAVencer(60))}
}

// seccionMembresias: clientes registrados y socios activos.
func (s *Servidor) seccionMembresias() map[string]any {
	return map[string]any{"clientes": len(s.app.registro.ListarUsuarios()),
		"socios_activos": s.app.membresias.SociosActivos()}
}

// seccionSoporte: tickets por estado.
func (s *Servidor) seccionSoporte() map[string]any {
	conteo := map[string]int{}
	for _, estado := range soporte.EstadosTicket { // array de 3 estados
		lista, err := s.app.mesa.ListarPorEstado(estado)
		if err != nil {
			conteo[estado] = -1 // no debería ocurrir: el estado es una constante válida
			continue
		}
		conteo[estado] = len(lista)
	}
	return map[string]any{"tickets": conteo}
}
