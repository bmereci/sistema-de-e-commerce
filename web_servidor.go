package main

// =====================================================================
// SERVIDOR WEB
// =====================================================================
//
// Este archivo crea la clase Servidor, que publica el sistema como una
// aplicación web: los servicios REST bajo /api/ (que reciben y devuelven
// JSON) y el sitio web de la carpeta web/.
//
// CONCURRENCIA: el paquete net/http atiende CADA petición en su propia
// goroutine. Si dos clientes compran al mismo tiempo, dos goroutines
// trabajan a la vez sobre los mismos objetos (catálogo, carritos, caja).
// Para evitar condiciones de carrera se usan:
//   - sync.RWMutex: varias peticiones de LECTURA pueden ejecutarse en
//     paralelo, pero una de ESCRITURA se ejecuta sola.
//   - sync/atomic: contadores de peticiones que se actualizan sin candado.
//   - goroutines + sync.WaitGroup + canales: en el reporte concurrente
//     (web_reporte.go) y en el simulador de compras (web_simulador.go).

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

// archivosWeb contiene el sitio web. La directiva go:embed incluye la
// carpeta web/ dentro del ejecutable: la aplicación funciona con un solo archivo.
//
//go:embed web
var archivosWeb embed.FS

// Servidor publica los objetos de la Aplicacion como servicios web.
type Servidor struct {
	app *Aplicacion // objetos de los 8 paquetes (los mismos que usa la terminal)

	// mu protege los datos compartidos entre goroutines.
	// RLock/RUnlock: lecturas (pueden ser muchas a la vez).
	// Lock/Unlock: escrituras (exclusivas).
	mu sync.RWMutex

	// Contadores atómicos: se incrementan desde muchas goroutines a la vez
	// sin usar el candado, con atomic.AddInt64 (ver la teoría de la unidad).
	peticionesTotales int64
	peticionesEnCurso int64
	maximoSimultaneas int64

	inicio time.Time // momento en que arrancó el servidor

	// latenciaPago simula el tiempo que tarda el banco en validar un pago.
	// Se espera FUERA del candado: muchas compras esperan en paralelo y
	// solo la parte que toca los datos se ejecuta de una en una.
	latenciaPago time.Duration
}

// NuevoServidor crea el servidor a partir de la aplicación.
// latenciaPago puede ser 0 (las pruebas lo usan así).
func NuevoServidor(app *Aplicacion, latenciaPago time.Duration) (*Servidor, error) {
	if app == nil {
		return nil, errors.New("el servidor necesita la aplicación")
	}
	if latenciaPago < 0 {
		return nil, errors.New("la latencia de pago no puede ser negativa")
	}
	return &Servidor{app: app, inicio: time.Now(), latenciaPago: latenciaPago}, nil
}

// Rutas arma la tabla de rutas del sitio y devuelve el manejador HTTP.
//
// Se usan los patrones de Go 1.22: "MÉTODO /ruta/{parametro}". El método
// HTTP es parte de la ruta y {parametro} se lee con r.PathValue.
// Cada ruta se envuelve con lectura(...) o escritura(...) según si solo
// consulta datos o si los modifica; así se elige el tipo de candado.
func (s *Servidor) Rutas() (http.Handler, error) {
	api := http.NewServeMux()

	// usuarios
	api.HandleFunc("POST /api/usuarios", s.escritura(s.registrarUsuario))
	api.HandleFunc("POST /api/login", s.lectura(s.iniciarSesion))
	api.HandleFunc("GET /api/usuarios/{cedula}", s.lectura(s.consultarUsuario))
	api.HandleFunc("PUT /api/usuarios/{cedula}/correo", s.escritura(s.actualizarCorreo))

	// catalogo y suplementos
	api.HandleFunc("GET /api/articulos", s.lectura(s.listarArticulos))
	api.HandleFunc("GET /api/articulos/{codigo}", s.lectura(s.consultarArticulo))
	api.HandleFunc("GET /api/suplementos", s.lectura(s.listarSuplementos))
	api.HandleFunc("GET /api/suplementos/{codigo}", s.lectura(s.consultarSuplemento))

	// carrito
	api.HandleFunc("GET /api/usuarios/{cedula}/carrito", s.escritura(s.verCarrito)) // escritura: puede crear el carrito
	api.HandleFunc("POST /api/usuarios/{cedula}/carrito", s.escritura(s.agregarAlCarrito))
	api.HandleFunc("DELETE /api/usuarios/{cedula}/carrito/{codigo}", s.escritura(s.quitarDelCarrito))

	// pedidos y pagos
	api.HandleFunc("POST /api/usuarios/{cedula}/pedidos", s.conLatencia(s.escritura(s.confirmarPedido)))
	api.HandleFunc("GET /api/usuarios/{cedula}/pedidos", s.lectura(s.historialPedidos))
	api.HandleFunc("DELETE /api/usuarios/{cedula}/pedidos/{id}", s.escritura(s.cancelarPedido))
	api.HandleFunc("GET /api/usuarios/{cedula}/pagos", s.lectura(s.pagosDeUsuario))

	// suscripciones
	api.HandleFunc("GET /api/planes", s.lectura(s.planesDisponibles))
	api.HandleFunc("GET /api/usuarios/{cedula}/suscripcion", s.lectura(s.consultarSuscripcion))
	api.HandleFunc("POST /api/usuarios/{cedula}/suscripcion", s.escritura(s.suscribir))
	api.HandleFunc("POST /api/usuarios/{cedula}/suscripcion/renovar", s.escritura(s.renovarSuscripcion))
	api.HandleFunc("PUT /api/usuarios/{cedula}/suscripcion/plan", s.escritura(s.cambiarPlan))
	api.HandleFunc("DELETE /api/usuarios/{cedula}/suscripcion", s.escritura(s.cancelarSuscripcion))

	// soporte (cliente)
	api.HandleFunc("POST /api/usuarios/{cedula}/tickets", s.escritura(s.crearTicket))
	api.HandleFunc("GET /api/usuarios/{cedula}/tickets", s.lectura(s.ticketsDeUsuario))

	// administración: requieren la cabecera X-Clave-Admin
	api.HandleFunc("POST /api/admin/articulos", s.soloAdmin(s.escritura(s.agregarArticulo)))
	api.HandleFunc("PUT /api/admin/articulos/{codigo}/precio", s.soloAdmin(s.escritura(s.actualizarPrecio)))
	api.HandleFunc("POST /api/admin/articulos/{codigo}/reponer", s.soloAdmin(s.escritura(s.reponerStock)))
	api.HandleFunc("POST /api/admin/suplementos", s.soloAdmin(s.escritura(s.agregarSuplemento)))
	api.HandleFunc("GET /api/admin/suplementos/por-vencer", s.soloAdmin(s.lectura(s.proximosAVencer)))
	api.HandleFunc("GET /api/admin/pedidos", s.soloAdmin(s.lectura(s.listarPedidos)))
	api.HandleFunc("PUT /api/admin/pedidos/{id}/estado", s.soloAdmin(s.escritura(s.actualizarEstado)))
	api.HandleFunc("GET /api/admin/tickets", s.soloAdmin(s.lectura(s.listarTickets)))
	api.HandleFunc("PUT /api/admin/tickets/{id}/respuesta", s.soloAdmin(s.escritura(s.responderTicket)))
	api.HandleFunc("PUT /api/admin/tickets/{id}/cerrar", s.soloAdmin(s.escritura(s.cerrarTicket)))
	api.HandleFunc("GET /api/admin/reporte", s.soloAdmin(s.lectura(s.reporte)))

	// estadísticas de concurrencia del servidor (no usan el candado: son atómicas)
	api.HandleFunc("GET /api/estadisticas", s.estadisticas)

	// Cualquier otra ruta bajo /api/ responde 404 en JSON.
	api.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		escribirError(w, errRutaNoExiste)
	})

	// El sitio web se sirve desde la carpeta embebida web/.
	sitio, err := fs.Sub(archivosWeb, "web")
	if err != nil {
		return nil, err
	}
	raiz := http.NewServeMux()
	raiz.Handle("/api/", api)
	raiz.Handle("/", http.FileServerFS(sitio))
	return s.contarPeticiones(raiz), nil
}

// ---------------------------------------------------------------------
// Middlewares: funciones que envuelven a un manejador para agregarle
// comportamiento antes y después de atender la petición.
// ---------------------------------------------------------------------

// lectura envuelve un manejador que solo consulta datos. Toma el candado
// en modo lectura: varias goroutines pueden estar aquí al mismo tiempo.
func (s *Servidor) lectura(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.mu.RLock()
		defer s.mu.RUnlock() // defer garantiza que se libere aunque ocurra un error
		h(w, r)
	}
}

// escritura envuelve un manejador que modifica datos. Toma el candado en
// modo exclusivo: mientras se ejecuta, ninguna otra goroutine lee ni escribe.
// Así, por ejemplo, dos compras simultáneas del último producto no pueden
// vender la misma unidad dos veces.
func (s *Servidor) escritura(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		h(w, r)
	}
}

// conLatencia espera latenciaPago ANTES de tomar el candado, como si
// consultara al banco. Mientras una goroutine espera aquí, las demás
// peticiones siguen atendiéndose: eso es concurrencia.
func (s *Servidor) conLatencia(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.latenciaPago > 0 {
			time.Sleep(s.latenciaPago)
		}
		h(w, r)
	}
}

// soloAdmin deja pasar la petición solo si trae la cabecera X-Clave-Admin correcta.
func (s *Servidor) soloAdmin(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Clave-Admin") != ClaveAdministrador {
			escribirError(w, errNoAutorizado)
			return
		}
		h(w, r)
	}
}

// contarPeticiones lleva la cuenta de las peticiones con operaciones
// atómicas y escribe una línea en la consola por cada una.
// Las operaciones atómicas evitan condiciones de carrera sin bloquear.
func (s *Servidor) contarPeticiones(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&s.peticionesTotales, 1)
		enCurso := atomic.AddInt64(&s.peticionesEnCurso, 1)
		defer atomic.AddInt64(&s.peticionesEnCurso, -1)

		// Se guarda el máximo de peticiones simultáneas con CompareAndSwap:
		// solo se reemplaza si nadie más lo cambió entre la lectura y la escritura.
		for {
			maximo := atomic.LoadInt64(&s.maximoSimultaneas)
			if enCurso <= maximo || atomic.CompareAndSwapInt64(&s.maximoSimultaneas, maximo, enCurso) {
				break
			}
		}

		inicio := time.Now()
		registro := &respuestaConEstado{ResponseWriter: w, estado: http.StatusOK}
		siguiente.ServeHTTP(registro, r)
		if r.URL.Path != "/api/estadisticas" { // se omite para no llenar la consola
			log.Printf("%-6s %-48s %d  %v", r.Method, r.URL.Path, registro.estado, time.Since(inicio).Round(time.Microsecond))
		}
	})
}

// respuestaConEstado recuerda el código HTTP enviado para mostrarlo en el log.
type respuestaConEstado struct {
	http.ResponseWriter
	estado int
}

// WriteHeader guarda el código antes de enviarlo.
func (r *respuestaConEstado) WriteHeader(estado int) {
	r.estado = estado
	r.ResponseWriter.WriteHeader(estado)
}

// estadisticas — GET /api/estadisticas
// Lee los contadores atómicos y el número de goroutines activas.
func (s *Servidor) estadisticas(w http.ResponseWriter, r *http.Request) {
	escribirJSON(w, http.StatusOK, estadisticasJSON{
		PeticionesTotales: atomic.LoadInt64(&s.peticionesTotales),
		PeticionesEnCurso: atomic.LoadInt64(&s.peticionesEnCurso),
		MaximoSimultaneas: atomic.LoadInt64(&s.maximoSimultaneas),
		GoroutinesActivas: runtime.NumGoroutine(),
		NucleosCPU:        runtime.NumCPU(),
		SegundosEncendido: int64(time.Since(s.inicio).Seconds()),
	})
}

// IniciarServidorWeb arranca el servidor en el puerto indicado y espera
// hasta que el usuario presione Ctrl+C.
//
// El apagado es ordenado: una goroutine escucha la señal del sistema
// operativo por un CANAL; al recibirla, Shutdown deja terminar las
// peticiones en curso (hasta 5 segundos) antes de cerrar.
func IniciarServidorWeb(app *Aplicacion, puerto int, latenciaPago time.Duration) error {
	srv, err := NuevoServidor(app, latenciaPago)
	if err != nil {
		return err
	}
	manejador, err := srv.Rutas()
	if err != nil {
		return err
	}
	servidorHTTP := &http.Server{
		Addr:              fmt.Sprintf(":%d", puerto),
		Handler:           manejador,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
	}

	// Canal que recibe la señal de interrupción (Ctrl+C) del sistema operativo.
	senales := make(chan os.Signal, 1)
	signal.Notify(senales, os.Interrupt, syscall.SIGTERM)

	// Canal para recibir el error del servidor desde su goroutine.
	errores := make(chan error, 1)
	go func() {
		fmt.Printf("Sitio web:       http://localhost:%d\n", puerto)
		fmt.Printf("Servicios REST:  http://localhost:%d/api/...\n", puerto)
		fmt.Println("Presione Ctrl+C para detener el servidor.")
		errores <- servidorHTTP.ListenAndServe()
	}()

	// select espera lo que ocurra primero: un error del servidor o la señal de apagado.
	select {
	case err := <-errores:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("el servidor se detuvo: %w", err)
	case <-senales:
		fmt.Println("\nDeteniendo el servidor...")
		ctx, cancelar := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancelar()
		if err := servidorHTTP.Shutdown(ctx); err != nil {
			return fmt.Errorf("no se pudo detener de forma ordenada: %w", err)
		}
		fmt.Println("Servidor detenido. ¡Hasta pronto!")
		return nil
	}
}
