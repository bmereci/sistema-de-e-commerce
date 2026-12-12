// Package soporte maneja la atención al cliente: quejas, reclamos,
// sugerencias y consultas, mediante tickets con seguimiento.
//
// Clases (structs) de este paquete:
//   - Ticket:    un caso enviado por un cliente.
//   - MesaAyuda: registra, responde y cierra los tickets.
package soporte

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Estados de un ticket.
const (
	EstadoAbierto    = "abierto"
	EstadoRespondido = "respondido"
	EstadoCerrado    = "cerrado"
)

// EstadosTicket es un ARRAY de tamaño fijo [3]: un ticket solo puede estar
// en uno de estos tres estados y esa cantidad nunca cambia, por eso se usa
// un array y no un slice (que sirve para listas que crecen).
var EstadosTicket = [3]string{EstadoAbierto, EstadoRespondido, EstadoCerrado}

// TiposValidos son los tipos de ticket que se aceptan. Es un SLICE porque
// el gimnasio podría agregar nuevos tipos en el futuro.
var TiposValidos = []string{"consulta", "sugerencia", "queja", "reclamo"}

// Errores del paquete.
var (
	ErrTipoInvalido       = errors.New("tipo no válido (consulta, sugerencia, queja, reclamo)")
	ErrMensajeCorto       = errors.New("describa su caso con al menos 10 caracteres")
	ErrRespuestaVacia     = errors.New("la respuesta no puede estar vacía")
	ErrTicketCerrado      = errors.New("el ticket ya está cerrado")
	ErrTicketNoEncontrado = errors.New("ticket no encontrado")
	ErrEstadoInvalido     = errors.New("estado no válido (abierto, respondido, cerrado)")
)

// =====================================================================
// CLASE Ticket
// =====================================================================

// Ticket es un caso de atención al cliente.
type Ticket struct {
	id        string
	cedula    string
	tipo      string
	mensaje   string
	estado    string
	respuesta string
	fecha     time.Time
}

// ---------- Getters ----------

// ID devuelve el número de ticket (TCK-0001).
func (t Ticket) ID() string { return t.id }

// Cedula devuelve la cédula del cliente que lo envió.
func (t Ticket) Cedula() string { return t.cedula }

// Tipo devuelve el tipo de caso.
func (t Ticket) Tipo() string { return t.tipo }

// Mensaje devuelve lo que escribió el cliente.
func (t Ticket) Mensaje() string { return t.mensaje }

// Estado devuelve abierto, respondido o cerrado.
func (t Ticket) Estado() string { return t.estado }

// Respuesta devuelve la respuesta del personal (vacía si aún no hay).
func (t Ticket) Respuesta() string { return t.respuesta }

// Fecha devuelve el momento en que se creó.
func (t Ticket) Fecha() time.Time { return t.fecha }

// ---------- Comportamiento ----------

// Responder guarda la respuesta y marca el ticket como respondido.
// No se puede responder un ticket cerrado ni con un texto vacío.
func (t *Ticket) Responder(respuesta string) error {
	if t.estado == EstadoCerrado {
		return ErrTicketCerrado
	}
	respuesta = strings.TrimSpace(respuesta)
	if respuesta == "" {
		return ErrRespuestaVacia
	}
	t.respuesta = respuesta
	t.estado = EstadoRespondido
	return nil
}

// Cerrar marca el caso como resuelto.
func (t *Ticket) Cerrar() error {
	if t.estado == EstadoCerrado {
		return ErrTicketCerrado
	}
	t.estado = EstadoCerrado
	return nil
}

// String muestra el ticket con su respuesta, si la tiene.
func (t Ticket) String() string {
	texto := fmt.Sprintf("%s [%s] %s - %s\n      \"%s\"", t.id, strings.ToUpper(t.estado), t.tipo, t.fecha.Format("2006-01-02 15:04"), t.mensaje)
	if t.respuesta != "" {
		texto += "\n      Respuesta: " + t.respuesta
	}
	return texto
}

// =====================================================================
// CLASE MesaAyuda
// =====================================================================

// MesaAyuda registra todos los tickets en el orden en que llegan.
type MesaAyuda struct {
	// SLICE: los tickets se atienden y listan en orden de llegada (TCK-0001,
	// TCK-0002...); el orden cronológico importa más que la búsqueda directa.
	tickets  []*Ticket
	contador int
}

// NuevaMesaAyuda crea una mesa de ayuda sin tickets.
func NuevaMesaAyuda() *MesaAyuda { return &MesaAyuda{} }

// CrearTicket registra un caso. Valida el tipo y que el mensaje tenga
// al menos 10 caracteres para que el personal entienda el problema.
func (m *MesaAyuda) CrearTicket(cedula, tipo, mensaje string) (*Ticket, error) {
	tipo = strings.ToLower(strings.TrimSpace(tipo))
	if !tipoValido(tipo) {
		return nil, fmt.Errorf("%w: %q", ErrTipoInvalido, tipo)
	}
	mensaje = strings.TrimSpace(mensaje)
	if len([]rune(mensaje)) < 10 {
		return nil, ErrMensajeCorto
	}
	m.contador++
	t := &Ticket{
		id: fmt.Sprintf("TCK-%04d", m.contador), cedula: cedula, tipo: tipo,
		mensaje: mensaje, estado: EstadoAbierto, fecha: time.Now(),
	}
	m.tickets = append(m.tickets, t)
	return t, nil
}

// BuscarTicket devuelve el ticket con ese número.
func (m *MesaAyuda) BuscarTicket(id string) (*Ticket, error) {
	id = strings.ToUpper(strings.TrimSpace(id))
	for _, t := range m.tickets {
		if t.id == id {
			return t, nil
		}
	}
	return nil, fmt.Errorf("%w: %s", ErrTicketNoEncontrado, id)
}

// ResponderTicket busca el ticket y le agrega la respuesta.
func (m *MesaAyuda) ResponderTicket(id, respuesta string) error {
	t, err := m.BuscarTicket(id)
	if err != nil {
		return err
	}
	return t.Responder(respuesta)
}

// CerrarTicket busca el ticket y lo cierra.
func (m *MesaAyuda) CerrarTicket(id string) error {
	t, err := m.BuscarTicket(id)
	if err != nil {
		return err
	}
	return t.Cerrar()
}

// TicketsDeUsuario devuelve los tickets de un cliente.
func (m *MesaAyuda) TicketsDeUsuario(cedula string) []*Ticket {
	lista := []*Ticket{}
	for _, t := range m.tickets {
		if t.cedula == cedula {
			lista = append(lista, t)
		}
	}
	return lista
}

// ListarPorEstado devuelve los tickets en un estado. Con texto vacío devuelve todos.
func (m *MesaAyuda) ListarPorEstado(estado string) ([]*Ticket, error) {
	estado = strings.ToLower(strings.TrimSpace(estado))
	if estado != "" && !estadoValido(estado) {
		return nil, fmt.Errorf("%w: %q", ErrEstadoInvalido, estado)
	}
	lista := []*Ticket{}
	for _, t := range m.tickets {
		if estado == "" || t.estado == estado {
			lista = append(lista, t)
		}
	}
	return lista, nil
}

// estadoValido recorre el array EstadosTicket buscando el estado.
func estadoValido(estado string) bool {
	for _, e := range EstadosTicket {
		if e == estado {
			return true
		}
	}
	return false
}

// tipoValido revisa si el tipo está en la lista de tipos permitidos.
func tipoValido(tipo string) bool {
	for _, permitido := range TiposValidos {
		if permitido == tipo {
			return true
		}
	}
	return false
}
