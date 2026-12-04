// Este archivo (y los archivos api_*.go, respuestas.go y json.go) forman la
// capa web de FitMarket dentro del paquete main. No es un paquete aparte:
// el sistema se organiza solo en los 8 paquetes de la planeación.
//
// La capa web ofrece dos cosas:
//   - 35 servicios web REST bajo /api/ que reciben y devuelven JSON.
//   - La interfaz web (carpeta web/) que consume esos servicios desde el navegador.
//
// La capa web no contiene reglas de negocio: solo traduce peticiones HTTP a
// llamadas a los métodos de las clases de los 8 paquetes del sistema
// (usuarios, catalogo, suplementos, carrito, pagos, pedidos, suscripciones y
// soporte) y traduce sus resultados y errores a respuestas HTTP.

package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"sync"
	"time"

	"fitmarket/carrito"
	"fitmarket/catalogo"
	"fitmarket/pagos"
	"fitmarket/pedidos"
	"fitmarket/soporte"
	"fitmarket/suplementos"
	"fitmarket/suscripciones"
	"fitmarket/usuarios"
)

// archivosWeb contiene la interfaz web. La directiva go:embed la incluye
// dentro del ejecutable, así la aplicación funciona con un solo archivo.
//
//go:embed web
var archivosWeb embed.FS

// Componentes agrupa los objetos de los 8 paquetes que necesita el servidor.
type Componentes struct {
	Registro   *usuarios.Registro
	Catalogo   *catalogo.Catalogo
	Inventario *suplementos.Inventario
	Pagos      *pagos.Procesador
	Membresias *suscripciones.Gestor
	Pedidos    *pedidos.GestorPedidos
	Soporte    *soporte.MesaAyuda
}

// Servidor agrupa los objetos del sistema y atiende las peticiones HTTP.
type Servidor struct {
	// mu protege todos los datos. El servidor atiende cada petición en una
	// gorutina distinta y los mapas de Go no se pueden modificar desde varias
	// gorutinas a la vez; con este candado las peticiones a /api/ se atienden
	// de una en una y los datos nunca quedan a medias.
	mu sync.Mutex

	registro   *usuarios.Registro
	tienda     *catalogo.Catalogo
	inventario *suplementos.Inventario
	procesador *pagos.Procesador
	membresias *suscripciones.Gestor
	pedidos    *pedidos.GestorPedidos
	mesa       *soporte.MesaAyuda
	carritos   map[string]*carrito.Carrito // un carrito por cédula de usuario
}

// NuevoServidor crea el servidor. Devuelve un error si falta algún
// componente, para no fallar más tarde con un puntero nulo.
func NuevoServidor(c Componentes) (*Servidor, error) {
	if c.Registro == nil || c.Catalogo == nil || c.Inventario == nil || c.Pagos == nil ||
		c.Membresias == nil || c.Pedidos == nil || c.Soporte == nil {
		return nil, ErrDependenciaNula
	}
	return &Servidor{
		registro: c.Registro, tienda: c.Catalogo, inventario: c.Inventario, procesador: c.Pagos,
		membresias: c.Membresias, pedidos: c.Pedidos, mesa: c.Soporte,
		carritos: make(map[string]*carrito.Carrito),
	}, nil
}

// Handler arma la tabla de rutas y devuelve el manejador HTTP completo.
//
// Se usan los patrones de Go 1.22 ("MÉTODO /ruta/{parametro}"): el método
// HTTP forma parte de la ruta y {parametro} se lee con r.PathValue.
func (s *Servidor) Handler() (http.Handler, error) {
	api := http.NewServeMux()

	// usuarios (4 servicios)
	api.HandleFunc("POST /api/usuarios", s.registrarUsuario)
	api.HandleFunc("POST /api/login", s.iniciarSesion)
	api.HandleFunc("GET /api/usuarios/{cedula}", s.consultarUsuario)
	api.HandleFunc("PUT /api/usuarios/{cedula}/correo", s.actualizarCorreo)

	// catalogo: ropa, calzado y accesorios (4 servicios)
	api.HandleFunc("GET /api/articulos", s.filtrarProductos)
	api.HandleFunc("GET /api/articulos/{codigo}", s.consultarProducto)
	api.HandleFunc("POST /api/articulos", s.agregarProducto)
	api.HandleFunc("PUT /api/articulos/{codigo}/precio", s.actualizarPrecio)

	// suplementos (4 servicios)
	api.HandleFunc("GET /api/suplementos", s.listarSuplementos)
	api.HandleFunc("GET /api/suplementos/por-vencer", s.proximosAVencer)
	api.HandleFunc("GET /api/suplementos/{codigo}", s.consultarSuplemento)
	api.HandleFunc("POST /api/suplementos", s.agregarSuplemento)

	// carrito (3 servicios)
	api.HandleFunc("GET /api/usuarios/{cedula}/carrito", s.verCarrito)
	api.HandleFunc("POST /api/usuarios/{cedula}/carrito", s.agregarAlCarrito)
	api.HandleFunc("DELETE /api/usuarios/{cedula}/carrito/{codigo}", s.quitarDelCarrito)

	// pedidos (5 servicios)
	api.HandleFunc("POST /api/usuarios/{cedula}/pedidos", s.confirmarPedido)
	api.HandleFunc("GET /api/usuarios/{cedula}/pedidos", s.historialPedidos)
	api.HandleFunc("GET /api/pedidos/{id}", s.consultarPedido)
	api.HandleFunc("PUT /api/pedidos/{id}/estado", s.actualizarEstado)
	api.HandleFunc("DELETE /api/pedidos/{id}", s.cancelarPedido)

	// pagos (3 servicios)
	api.HandleFunc("GET /api/pagos/metodos", s.metodosPago)
	api.HandleFunc("GET /api/pagos/{id}", s.consultarPago)
	api.HandleFunc("GET /api/usuarios/{cedula}/pagos", s.pagosDeUsuario)

	// suscripciones (6 servicios)
	api.HandleFunc("GET /api/planes", s.planesDisponibles)
	api.HandleFunc("POST /api/usuarios/{cedula}/suscripcion", s.suscribir)
	api.HandleFunc("GET /api/usuarios/{cedula}/suscripcion", s.consultarSuscripcion)
	api.HandleFunc("PUT /api/usuarios/{cedula}/suscripcion/plan", s.cambiarPlan)
	api.HandleFunc("POST /api/usuarios/{cedula}/suscripcion/renovar", s.renovarSuscripcion)
	api.HandleFunc("DELETE /api/usuarios/{cedula}/suscripcion", s.cancelarSuscripcion)

	// soporte (6 servicios)
	api.HandleFunc("POST /api/usuarios/{cedula}/tickets", s.crearTicket)
	api.HandleFunc("GET /api/usuarios/{cedula}/tickets", s.ticketsDeUsuario)
	api.HandleFunc("GET /api/tickets", s.listarPorEstado)
	api.HandleFunc("GET /api/tickets/{id}", s.consultarTicket)
	api.HandleFunc("PUT /api/tickets/{id}/respuesta", s.responderTicket)
	api.HandleFunc("PUT /api/tickets/{id}/cerrar", s.cerrarTicket)

	// Cualquier otra ruta bajo /api/ responde 404 en JSON.
	api.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		escribirError(w, ErrRutaNoExiste)
	})

	// La interfaz web se sirve desde la carpeta embebida web/.
	web, err := fs.Sub(archivosWeb, "web")
	if err != nil {
		return nil, err
	}

	raiz := http.NewServeMux()
	raiz.Handle("/api/", s.conCandado(api))
	raiz.Handle("/", http.FileServerFS(web))
	return registrarPeticiones(raiz), nil
}

// conCandado envuelve un manejador para que tome el candado mu antes de
// atender la petición y lo libere al terminar (middleware).
func (s *Servidor) conCandado(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		siguiente.ServeHTTP(w, r)
	})
}

// registroRespuesta guarda el código HTTP que se envió, para mostrarlo en el log.
type registroRespuesta struct {
	http.ResponseWriter
	estado int
}

// WriteHeader guarda el código antes de enviarlo.
func (rr *registroRespuesta) WriteHeader(estado int) {
	rr.estado = estado
	rr.ResponseWriter.WriteHeader(estado)
}

// registrarPeticiones escribe en la consola una línea por cada petición
// (método, ruta, código de respuesta y duración).
func registrarPeticiones(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		rr := &registroRespuesta{ResponseWriter: w, estado: http.StatusOK}
		siguiente.ServeHTTP(rr, r)
		log.Printf("%-6s %-45s %d  %v", r.Method, r.URL.Path, rr.estado, time.Since(inicio).Round(time.Microsecond))
	})
}
