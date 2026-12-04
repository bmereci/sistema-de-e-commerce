package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"

	"fitmarket/carrito"
	"fitmarket/catalogo"
	"fitmarket/pagos"
	"fitmarket/pedidos"
	"fitmarket/soporte"
	"fitmarket/suplementos"
	"fitmarket/suscripciones"
	"fitmarket/usuarios"
)

// Errores propios de la capa web.
var (
	ErrDependenciaNula   = errors.New("el servidor necesita los componentes de los 8 paquetes")
	ErrSolicitudInvalida = errors.New("el cuerpo de la solicitud no es un JSON válido")
	ErrParametroInvalido = errors.New("parámetro de consulta no válido")
	ErrProductoNoExiste  = errors.New("no existe un producto con ese código")
	ErrRutaNoExiste      = errors.New("el servicio solicitado no existe")
)

// tamanoMaximo limita el cuerpo de las peticiones a 1 MB para evitar abusos.
const tamanoMaximo = 1 << 20

// respuestaError es el formato JSON de todos los errores: {"error": "mensaje"}.
type respuestaError struct {
	Error string `json:"error"`
}

// escribirJSON envía un valor como JSON con el código HTTP indicado.
// Si la codificación falla, se registra en el log: la cabecera ya se envió
// y no es posible cambiar la respuesta.
func escribirJSON(w http.ResponseWriter, estado int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(estado)
	if err := json.NewEncoder(w).Encode(valor); err != nil {
		log.Println("no se pudo escribir la respuesta JSON:", err)
	}
}

// escribirError traduce un error del sistema a su código HTTP y lo envía como JSON.
func escribirError(w http.ResponseWriter, err error) {
	escribirJSON(w, estadoHTTP(err), respuestaError{Error: err.Error()})
}

// leerJSON decodifica el cuerpo de la petición en destino.
// Rechaza campos desconocidos para detectar errores de escritura en el cliente.
func leerJSON(r *http.Request, destino any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, tamanoMaximo))
	dec.DisallowUnknownFields()
	if err := dec.Decode(destino); err != nil {
		return fmt.Errorf("%w: %v", ErrSolicitudInvalida, err)
	}
	return nil
}

// Grupos de errores según el código HTTP que les corresponde.
var (
	// 404 Not Found: el recurso pedido no existe.
	erroresNoEncontrado = []error{
		usuarios.ErrUsuarioNoEncontrado, catalogo.ErrArticuloNoEncontrado,
		suplementos.ErrSuplementoNoEncontrado, carrito.ErrProductoNoEnCarrito,
		suscripciones.ErrSinSuscripcion, ErrProductoNoExiste, ErrRutaNoExiste,
		pagos.ErrPagoNoEncontrado, pedidos.ErrPedidoNoEncontrado, soporte.ErrTicketNoEncontrado,
	}
	// 409 Conflict: la petición es válida pero choca con el estado actual.
	erroresConflicto = []error{
		usuarios.ErrUsuarioExiste, usuarios.ErrCorreoRegistrado,
		catalogo.ErrArticuloExiste, suplementos.ErrSuplementoExiste,
		suscripciones.ErrSuscripcionActiva, suscripciones.ErrSuscripcionCancelada,
		suscripciones.ErrMismoPlan, carrito.ErrSinDisponibilidad, carrito.ErrCarritoVacio,
		catalogo.ErrStockInsuficiente, suplementos.ErrStockInsuficiente, suplementos.ErrVencido,
		pagos.ErrPagoYaReembolsado, pedidos.ErrTransicionInvalida, pedidos.ErrNoCancelable,
		soporte.ErrTicketCerrado,
	}
	// 401 Unauthorized: credenciales incorrectas.
	erroresAutenticacion = []error{usuarios.ErrCredenciales}
)

// estadoHTTP decide el código HTTP de un error con errors.Is, que reconoce
// el error aunque venga envuelto con fmt.Errorf("...: %w", err).
// Todo error que no esté en los grupos anteriores es un dato no válido
// enviado por el cliente (400 Bad Request): cédula corta, precio negativo, etc.
func estadoHTTP(err error) int {
	switch {
	case coincide(err, erroresNoEncontrado):
		return http.StatusNotFound
	case coincide(err, erroresConflicto):
		return http.StatusConflict
	case coincide(err, erroresAutenticacion):
		return http.StatusUnauthorized
	case errors.Is(err, ErrDependenciaNula):
		return http.StatusInternalServerError
	default:
		return http.StatusBadRequest
	}
}

// coincide indica si err es (o envuelve) alguno de los errores de la lista.
func coincide(err error, lista []error) bool {
	for _, objetivo := range lista {
		if errors.Is(err, objetivo) {
			return true
		}
	}
	return false
}
