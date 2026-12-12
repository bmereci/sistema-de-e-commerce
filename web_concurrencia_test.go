package main

// =====================================================================
// PRUEBAS DE CONCURRENCIA
// =====================================================================
// Lanzan muchas goroutines contra el servidor al mismo tiempo.
// Se deben ejecutar con el detector de carreras de Go:
//     go test -race -run Concurrencia -v
// Si dos goroutines tocaran el mismo dato sin protección, -race lo
// informa como "DATA RACE" y la prueba falla.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// enviarComoAdmin hace una petición con la cabecera X-Clave-Admin.
func enviarComoAdmin(api *ClienteAPI, metodo, ruta string, cuerpo, destino any) (int, error) {
	var datos []byte
	if cuerpo != nil {
		var err error
		if datos, err = json.Marshal(cuerpo); err != nil {
			return 0, err
		}
	}
	req, err := http.NewRequest(metodo, api.base+ruta, bytes.NewReader(datos))
	if err != nil {
		return 0, err
	}
	req.Header.Set("X-Clave-Admin", ClaveAdministrador)
	resp, err := api.http.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if destino != nil {
		if err := json.NewDecoder(resp.Body).Decode(destino); err != nil {
			return resp.StatusCode, err
		}
	}
	return resp.StatusCode, nil
}

// prepararCompradores registra n clientes con 1 unidad de codigo en su carrito.
func prepararCompradores(t *testing.T, api *ClienteAPI, n int, codigo string) []string {
	t.Helper()
	cedulas := make([]string, n)
	for i := range cedulas {
		cedulas[i] = fmt.Sprintf("09%08d", i)
		alta := solicitudRegistro{Cedula: cedulas[i], Nombre: fmt.Sprintf("Comprador %d", i), Correo: fmt.Sprintf("c%d@prueba.com", i), Clave: "clave123"}
		pedir(t, api, "POST", "/api/usuarios", alta, nil, 201)
		pedir(t, api, "POST", "/api/usuarios/"+cedulas[i]+"/carrito", map[string]any{"codigo": codigo, "cantidad": 1}, nil, 200)
	}
	return cedulas
}

// TestConcurrenciaUltimasUnidades: 50 compradores, 5 guantes.
// Exactamente 5 compras deben tener éxito y el stock debe quedar en 0.
func TestConcurrenciaUltimasUnidades(t *testing.T) {
	api := nuevoServidorDePrueba(t)
	cedulas := prepararCompradores(t, api, 50, "A001")

	var exitos, sinStock, otros int64 // contadores atómicos
	salida := make(chan struct{})     // todas las goroutines arrancan juntas
	var grupo sync.WaitGroup
	for _, cedula := range cedulas {
		grupo.Add(1)
		go func(cedula string) {
			defer grupo.Done()
			<-salida
			estado, err := api.Enviar("POST", "/api/usuarios/"+cedula+"/pedidos",
				map[string]any{"metodo_pago": map[string]string{"tipo": "efectivo"}}, nil)
			switch {
			case err == nil && estado == http.StatusCreated:
				atomic.AddInt64(&exitos, 1)
			case err == nil && estado == http.StatusConflict:
				atomic.AddInt64(&sinStock, 1)
			default:
				atomic.AddInt64(&otros, 1)
			}
		}(cedula)
	}
	close(salida)
	grupo.Wait()

	var a articuloJSON
	pedir(t, api, "GET", "/api/articulos/A001", nil, &a, 200)
	t.Logf("éxitos=%d sin stock=%d otros=%d stock final=%d", exitos, sinStock, otros, a.Stock)
	if exitos != 5 || sinStock != 45 || otros != 0 || a.Stock != 0 {
		t.Errorf("resultado incoherente: éxitos=%d sinStock=%d otros=%d stock=%d", exitos, sinStock, otros, a.Stock)
	}
	var lista []pedidoJSON
	if codigo, err := enviarComoAdmin(api, "GET", "/api/admin/pedidos", nil, &lista); err != nil || codigo != 200 || len(lista) != 5 {
		t.Errorf("deben existir 5 pedidos, hay %d (HTTP %d, %v)", len(lista), codigo, err)
	}
}

// TestConcurrenciaLecturasYEscrituras mezcla, al mismo tiempo, lecturas del
// catálogo, cambios de precio, altas de usuarios y reportes.
func TestConcurrenciaLecturasYEscrituras(t *testing.T) {
	api := nuevoServidorDePrueba(t)
	var grupo sync.WaitGroup
	errores := make(chan error, 400)

	tarea := func(f func(i int) error) {
		for i := 0; i < 40; i++ {
			grupo.Add(1)
			go func(i int) {
				defer grupo.Done()
				if err := f(i); err != nil {
					errores <- err
				}
			}(i)
		}
	}
	esperar := func(estado int, err error, esperado int, que string) error {
		if err != nil {
			return err
		}
		if estado != esperado {
			return fmt.Errorf("%s: HTTP %d", que, estado)
		}
		return nil
	}
	tarea(func(i int) error { // lecturas
		var l []articuloJSON
		estado, err := api.Enviar("GET", "/api/articulos", nil, &l)
		return esperar(estado, err, 200, "listar")
	})
	tarea(func(i int) error { // escrituras: precio
		estado, err := enviarComoAdmin(api, "PUT", "/api/admin/articulos/R002/precio", map[string]float64{"precio": float64(20 + i)}, nil)
		return esperar(estado, err, 200, "precio")
	})
	tarea(func(i int) error { // escrituras: registro
		alta := solicitudRegistro{Cedula: fmt.Sprintf("08%08d", i), Nombre: "Cliente Concurrente", Correo: fmt.Sprintf("cc%d@prueba.com", i), Clave: "clave123"}
		estado, err := api.Enviar("POST", "/api/usuarios", alta, nil)
		return esperar(estado, err, 201, "registro")
	})
	tarea(func(i int) error { // lecturas con goroutines internas
		var r reporteJSON
		estado, err := enviarComoAdmin(api, "GET", "/api/admin/reporte", nil, &r)
		if err == nil && !r.Completo {
			return fmt.Errorf("reporte incompleto")
		}
		return esperar(estado, err, 200, "reporte")
	})
	grupo.Wait()
	close(errores)
	for err := range errores {
		t.Error(err)
	}
	var r reporteJSON
	if _, err := enviarComoAdmin(api, "GET", "/api/admin/reporte", nil, &r); err != nil {
		t.Fatal(err)
	}
	for _, s := range r.Secciones {
		if s.Nombre == "membresias" && s.Datos["clientes"] != float64(41) {
			t.Errorf("se esperaban 41 clientes (1 + 40), hay %v", s.Datos["clientes"])
		}
	}
}

// TestConcurrenciaContadoresAtomicos: los contadores no pierden peticiones.
func TestConcurrenciaContadoresAtomicos(t *testing.T) {
	api, srv := nuevoServidorConAcceso(t)
	const n = 200
	var grupo sync.WaitGroup
	for i := 0; i < n; i++ {
		grupo.Add(1)
		go func() {
			defer grupo.Done()
			if _, err := api.Enviar("GET", "/api/planes", nil, nil); err != nil {
				t.Error(err)
			}
		}()
	}
	grupo.Wait()
	if total := atomic.LoadInt64(&srv.peticionesTotales); total != n {
		t.Errorf("peticiones contadas = %d, se esperaban %d", total, n)
	}
	if enCurso := atomic.LoadInt64(&srv.peticionesEnCurso); enCurso != 0 {
		t.Errorf("al terminar no debe quedar ninguna en curso: %d", enCurso)
	}
}

// TestConcurrenciaLatenciaEnParalelo: con 50 ms de "banco" por compra,
// 10 compras simultáneas deben tardar mucho menos que 10 × 50 ms, porque
// la espera ocurre fuera del candado (en paralelo).
func TestConcurrenciaLatenciaEnParalelo(t *testing.T) {
	app, err := NuevaAplicacion()
	if err != nil {
		t.Fatal(err)
	}
	srv, err := NuevoServidor(app, 50*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	h, err := srv.Rutas()
	if err != nil {
		t.Fatal(err)
	}
	ts := newServidorHTTP(t, h)
	api := NuevoClienteAPI(ts)
	cedulas := prepararCompradores(t, api, 10, "R001")

	inicio := time.Now()
	var grupo sync.WaitGroup
	for _, c := range cedulas {
		grupo.Add(1)
		go func(c string) {
			defer grupo.Done()
			if estado, err := api.Enviar("POST", "/api/usuarios/"+c+"/pedidos",
				map[string]any{"metodo_pago": map[string]string{"tipo": "efectivo"}}, nil); err != nil || estado != 201 {
				t.Errorf("compra de %s: HTTP %d %v", c, estado, err)
			}
		}(c)
	}
	grupo.Wait()
	duracion := time.Since(inicio)
	t.Logf("10 compras con 50 ms de latencia cada una: %v (secuencial serían 500 ms); máximo simultáneas: %d",
		duracion.Round(time.Millisecond), atomic.LoadInt64(&srv.maximoSimultaneas))
	if duracion >= 400*time.Millisecond {
		t.Errorf("las compras no se atendieron en paralelo: %v", duracion)
	}
}

// TestNuevoServidorValidaciones: el constructor rechaza datos inválidos.
func TestNuevoServidorValidaciones(t *testing.T) {
	if _, err := NuevoServidor(nil, 0); err == nil {
		t.Error("sin aplicación: se esperaba error")
	}
	app, err := NuevaAplicacion()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NuevoServidor(app, -time.Second); err == nil {
		t.Error("latencia negativa: se esperaba error")
	}
}

// newServidorHTTP levanta un servidor de prueba con el manejador dado y devuelve su URL.
func newServidorHTTP(t *testing.T, h http.Handler) string {
	t.Helper()
	ts := httptest.NewServer(h)
	t.Cleanup(ts.Close)
	return ts.URL
}
