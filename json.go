package main

import (
	"fitmarket/carrito"
	"fitmarket/catalogo"
	"fitmarket/pagos"
	"fitmarket/pedidos"
	"fitmarket/soporte"
	"fitmarket/suplementos"
	"fitmarket/suscripciones"
	"fitmarket/usuarios"
)

// Este archivo define cómo se ven los objetos en JSON.
//
// Las clases del sistema tienen sus campos privados (encapsulación), así que
// el paquete encoding/json no puede leerlos. Por eso se usan estructuras de
// transferencia (DTO) con campos públicos y etiquetas json, que se llenan
// usando los getters de cada clase. La clave del usuario nunca se incluye.

type usuarioJSON struct {
	Cedula string `json:"cedula"`
	Nombre string `json:"nombre"`
	Correo string `json:"correo"`
}

func aUsuarioJSON(u *usuarios.Usuario) usuarioJSON {
	return usuarioJSON{Cedula: u.Cedula(), Nombre: u.Nombre(), Correo: u.Correo()}
}

type articuloJSON struct {
	Codigo    string  `json:"codigo"`
	Nombre    string  `json:"nombre"`
	Categoria string  `json:"categoria"`
	Precio    float64 `json:"precio"`
	Stock     int     `json:"stock"`
}

func aArticuloJSON(a *catalogo.Articulo) articuloJSON {
	return articuloJSON{Codigo: a.Codigo(), Nombre: a.Nombre(), Categoria: a.Categoria(), Precio: a.Precio(), Stock: a.Stock()}
}

func aListaArticulos(lista []*catalogo.Articulo) []articuloJSON {
	resultado := make([]articuloJSON, 0, len(lista))
	for _, a := range lista {
		resultado = append(resultado, aArticuloJSON(a))
	}
	return resultado
}

type suplementoJSON struct {
	Codigo  string  `json:"codigo"`
	Nombre  string  `json:"nombre"`
	Tipo    string  `json:"tipo"`
	Sabor   string  `json:"sabor"`
	Precio  float64 `json:"precio"`
	Stock   int     `json:"stock"`
	Vence   string  `json:"vence"`
	Vencido bool    `json:"vencido"`
}

func aSuplementoJSON(s *suplementos.Suplemento) suplementoJSON {
	return suplementoJSON{
		Codigo: s.Codigo(), Nombre: s.Nombre(), Tipo: s.Tipo(), Sabor: s.Sabor(),
		Precio: s.Precio(), Stock: s.Stock(), Vence: s.Vence().Format(suplementos.FormatoFecha), Vencido: s.EstaVencido(),
	}
}

func aListaSuplementos(lista []*suplementos.Suplemento) []suplementoJSON {
	resultado := make([]suplementoJSON, 0, len(lista))
	for _, s := range lista {
		resultado = append(resultado, aSuplementoJSON(s))
	}
	return resultado
}

type itemJSON struct {
	Codigo   string  `json:"codigo"`
	Nombre   string  `json:"nombre"`
	Precio   float64 `json:"precio"`
	Cantidad int     `json:"cantidad"`
	Subtotal float64 `json:"subtotal"`
}

type carritoJSON struct {
	Cedula string     `json:"cedula"`
	Items  []itemJSON `json:"items"`
	Total  float64    `json:"total"`
}

// aCarritoJSON recorre las líneas del carrito. Cada línea guarda un Vendible,
// así que aquí no importa si el producto es un artículo o un suplemento.
func aCarritoJSON(c *carrito.Carrito) carritoJSON {
	items := []itemJSON{}
	for _, it := range c.VerCarrito() {
		p := it.Producto()
		items = append(items, itemJSON{Codigo: p.Codigo(), Nombre: p.Nombre(), Precio: p.Precio(), Cantidad: it.Cantidad(), Subtotal: it.Subtotal()})
	}
	return carritoJSON{Cedula: c.Propietario().Cedula(), Items: items, Total: c.CalcularTotal()}
}

type planJSON struct {
	Nombre        string  `json:"nombre"`
	Precio        float64 `json:"precio"`
	DuracionMeses int     `json:"duracion_meses"`
}

func aPlanJSON(p suscripciones.Plan) planJSON {
	return planJSON{Nombre: p.Nombre(), Precio: p.Precio(), DuracionMeses: p.DuracionMeses()}
}

type suscripcionJSON struct {
	Cedula        string   `json:"cedula"`
	Plan          planJSON `json:"plan"`
	Inicio        string   `json:"inicio"`
	Vence         string   `json:"vence"`
	Estado        string   `json:"estado"`
	DiasRestantes int      `json:"dias_restantes"`
}

func aSuscripcionJSON(s *suscripciones.Suscripcion) suscripcionJSON {
	estado := "activa"
	if s.Cancelada() {
		estado = "cancelada"
	} else if !s.EstaActiva() {
		estado = "vencida"
	}
	return suscripcionJSON{
		Cedula: s.Usuario().Cedula(), Plan: aPlanJSON(s.Plan()),
		Inicio: s.Inicio().Format("2006-01-02"), Vence: s.Vence().Format("2006-01-02"),
		Estado: estado, DiasRestantes: s.DiasRestantes(),
	}
}

type pagoJSON struct {
	ID          string  `json:"id"`
	Cedula      string  `json:"cedula"`
	Monto       float64 `json:"monto"`
	Metodo      string  `json:"metodo"`
	Concepto    string  `json:"concepto"`
	Fecha       string  `json:"fecha"`
	Reembolsado bool    `json:"reembolsado"`
}

func aPagoJSON(p *pagos.Pago) pagoJSON {
	return pagoJSON{ID: p.ID(), Cedula: p.Cedula(), Monto: p.Monto(), Metodo: p.Metodo(), Concepto: p.Concepto(),
		Fecha: p.Fecha().Format("2006-01-02 15:04"), Reembolsado: p.Reembolsado()}
}

type lineaJSON struct {
	Codigo         string  `json:"codigo"`
	Nombre         string  `json:"nombre"`
	PrecioUnitario float64 `json:"precio_unitario"`
	Cantidad       int     `json:"cantidad"`
	Subtotal       float64 `json:"subtotal"`
}

type pedidoJSON struct {
	ID        string      `json:"id"`
	Cedula    string      `json:"cedula"`
	Fecha     string      `json:"fecha"`
	Lineas    []lineaJSON `json:"lineas"`
	Subtotal  float64     `json:"subtotal"`
	Descuento float64     `json:"descuento"`
	Total     float64     `json:"total"`
	Estado    string      `json:"estado"`
	Pago      pagoJSON    `json:"pago"`
}

func aPedidoJSON(p *pedidos.Pedido) pedidoJSON {
	lineas := []lineaJSON{}
	for _, l := range p.Lineas() {
		lineas = append(lineas, lineaJSON{Codigo: l.Producto().Codigo(), Nombre: l.Producto().Nombre(),
			PrecioUnitario: l.PrecioUnitario(), Cantidad: l.Cantidad(), Subtotal: l.Subtotal()})
	}
	return pedidoJSON{ID: p.ID(), Cedula: p.Usuario().Cedula(), Fecha: p.Fecha().Format("2006-01-02 15:04"),
		Lineas: lineas, Subtotal: p.Subtotal(), Descuento: p.Descuento(), Total: p.Total(),
		Estado: p.Estado(), Pago: aPagoJSON(p.Pago())}
}

type ticketJSON struct {
	ID        string `json:"id"`
	Cedula    string `json:"cedula"`
	Tipo      string `json:"tipo"`
	Mensaje   string `json:"mensaje"`
	Estado    string `json:"estado"`
	Respuesta string `json:"respuesta"`
	Creado    string `json:"creado"`
}

func aTicketJSON(t *soporte.Ticket) ticketJSON {
	return ticketJSON{ID: t.ID(), Cedula: t.Usuario().Cedula(), Tipo: t.Tipo(), Mensaje: t.Mensaje(),
		Estado: t.Estado(), Respuesta: t.Respuesta(), Creado: t.Creado().Format("2006-01-02 15:04")}
}

// suscripcionConPagoJSON es la respuesta de suscribir y renovar: la membresía y el comprobante.
type suscripcionConPagoJSON struct {
	Suscripcion suscripcionJSON `json:"suscripcion"`
	Pago        pagoJSON        `json:"pago"`
}
