// Package pagos simula el cobro de las compras y de las membresías.
// No se conecta a ningún banco: valida el método de pago, registra el
// cobro y entrega un comprobante (PAG-0001, PAG-0002...).
//
// Interfaz de este paquete:
//   - MetodoPago: lo que debe hacer cualquier forma de pago.
//     La cumplen Tarjeta, Transferencia y Efectivo.
//
// Clases (structs) de este paquete:
//   - Tarjeta, Transferencia, Efectivo: formas de pago.
//   - Pago: un cobro realizado, con su comprobante.
//   - Caja: registra los pagos, los busca y los reembolsa.
//
// Tipo de error propio:
//   - ErrorPagoRechazado: indica qué método rechazó el pago y por qué.
package pagos

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode"
)

// LimiteTarjeta es el monto máximo que se puede cobrar con tarjeta en una
// sola operación. Sirve para simular un rechazo del banco.
const LimiteTarjeta = 500.0

// Errores del paquete.
var (
	ErrMontoInvalido     = errors.New("el monto debe ser mayor que cero")
	ErrMetodoNulo        = errors.New("debe elegir un método de pago")
	ErrDatoInvalido      = errors.New("dato de pago no válido")
	ErrPagoNoEncontrado  = errors.New("pago no encontrado")
	ErrPagoYaReembolsado = errors.New("el pago ya fue reembolsado")
)

// ErrorPagoRechazado es un error propio: guarda el método y el motivo
// del rechazo. Cumple la interfaz error con su método Error().
// Sus campos son públicos a propósito: un error es un dato de solo lectura
// que el programa principal consulta (con errors.As) para dar un mensaje claro.
type ErrorPagoRechazado struct {
	Metodo string
	Motivo string
}

// Error devuelve el texto del rechazo.
func (e ErrorPagoRechazado) Error() string {
	return fmt.Sprintf("pago rechazado (%s): %s", e.Metodo, e.Motivo)
}

// =====================================================================
// INTERFAZ MetodoPago y sus tres implementaciones
// =====================================================================

// MetodoPago es la interfaz que cumple cualquier forma de pago.
// La Caja cobra con un MetodoPago sin saber si es tarjeta, transferencia
// o efectivo: cada uno decide si autoriza el cobro (polimorfismo).
type MetodoPago interface {
	Nombre() string                // nombre para mostrar en el comprobante
	Autorizar(monto float64) error // nil si el cobro se aprueba
}

// ---------- Tarjeta ----------

// Tarjeta representa una tarjeta de crédito o débito.
// Por seguridad solo se guardan los últimos 4 dígitos.
type Tarjeta struct {
	ultimos4 string
	titular  string
}

// NuevaTarjeta valida que el número tenga 16 dígitos y que haya titular.
func NuevaTarjeta(numero, titular string) (*Tarjeta, error) {
	numero = strings.ReplaceAll(strings.TrimSpace(numero), " ", "")
	if len(numero) != 16 {
		return nil, fmt.Errorf("%w: el número de tarjeta debe tener 16 dígitos", ErrDatoInvalido)
	}
	for _, c := range numero {
		if !unicode.IsDigit(c) {
			return nil, fmt.Errorf("%w: el número de tarjeta solo puede tener dígitos", ErrDatoInvalido)
		}
	}
	if strings.TrimSpace(titular) == "" {
		return nil, fmt.Errorf("%w: falta el nombre del titular", ErrDatoInvalido)
	}
	return &Tarjeta{ultimos4: numero[12:], titular: strings.TrimSpace(titular)}, nil
}

// Nombre muestra la tarjeta oculta, por ejemplo "tarjeta ****1234".
func (t Tarjeta) Nombre() string { return "tarjeta ****" + t.ultimos4 }

// Autorizar rechaza montos mayores al límite de la tarjeta.
func (t Tarjeta) Autorizar(monto float64) error {
	if monto > LimiteTarjeta {
		return ErrorPagoRechazado{Metodo: t.Nombre(), Motivo: fmt.Sprintf("supera el límite de $%.2f", LimiteTarjeta)}
	}
	return nil
}

// ---------- Transferencia ----------

// Transferencia representa un pago desde una cuenta bancaria.
type Transferencia struct {
	banco      string
	referencia string
}

// NuevaTransferencia valida que haya banco y un número de referencia.
func NuevaTransferencia(banco, referencia string) (*Transferencia, error) {
	if strings.TrimSpace(banco) == "" {
		return nil, fmt.Errorf("%w: falta el banco", ErrDatoInvalido)
	}
	if len(strings.TrimSpace(referencia)) < 4 {
		return nil, fmt.Errorf("%w: la referencia debe tener al menos 4 caracteres", ErrDatoInvalido)
	}
	return &Transferencia{banco: strings.TrimSpace(banco), referencia: strings.TrimSpace(referencia)}, nil
}

// Nombre muestra el banco y la referencia.
func (t Transferencia) Nombre() string { return "transferencia " + t.banco + " ref. " + t.referencia }

// Autorizar: una transferencia con referencia válida siempre se aprueba.
func (t Transferencia) Autorizar(monto float64) error { return nil }

// ---------- Efectivo ----------

// Efectivo representa un pago en la recepción del gimnasio.
type Efectivo struct{}

// Nombre devuelve "efectivo".
func (Efectivo) Nombre() string { return "efectivo" }

// Autorizar: en recepción no se aceptan pagos en efectivo mayores a $1000.
func (Efectivo) Autorizar(monto float64) error {
	if monto > 1000 {
		return ErrorPagoRechazado{Metodo: "efectivo", Motivo: "los pagos mayores a $1000 deben hacerse por transferencia"}
	}
	return nil
}

// =====================================================================
// CLASE Pago
// =====================================================================

// Pago es un cobro ya realizado. No tiene setters públicos porque un
// comprobante no debe modificarse; solo la Caja puede marcarlo como
// reembolsado (están en el mismo paquete).
type Pago struct {
	id          string
	cedula      string
	concepto    string
	monto       float64
	metodo      string
	fecha       time.Time
	reembolsado bool
}

// ID devuelve el número de comprobante.
func (p Pago) ID() string { return p.id }

// Cedula devuelve la cédula del cliente que pagó.
func (p Pago) Cedula() string { return p.cedula }

// Concepto describe qué se pagó (un pedido o una membresía).
func (p Pago) Concepto() string { return p.concepto }

// Monto devuelve el valor cobrado.
func (p Pago) Monto() float64 { return p.monto }

// Metodo devuelve el método con el que se pagó.
func (p Pago) Metodo() string { return p.metodo }

// Fecha devuelve la fecha y hora del cobro.
func (p Pago) Fecha() time.Time { return p.fecha }

// Reembolsado indica si el dinero ya fue devuelto.
func (p Pago) Reembolsado() bool { return p.reembolsado }

// String muestra el comprobante en una línea.
func (p Pago) String() string {
	estado := "cobrado"
	if p.reembolsado {
		estado = "REEMBOLSADO"
	}
	return fmt.Sprintf("%s  %s  $%8.2f  %-26s %-30s %s", p.id, p.fecha.Format("2006-01-02 15:04"), p.monto, p.concepto, p.metodo, estado)
}

// =====================================================================
// CLASE Caja
// =====================================================================

// Caja registra todos los pagos del sistema, en el orden en que ocurren.
type Caja struct {
	// SLICE: la caja es un registro histórico; los pagos se agregan al final
	// (append) y el orden cronológico se conserva para el historial.
	pagos    []*Pago
	contador int // último número de comprobante usado
}

// NuevaCaja crea una caja sin pagos.
func NuevaCaja() *Caja { return &Caja{} }

// ProcesarPago cobra un monto con el método elegido.
// Pasos: validar el monto, pedir autorización al método de pago (cada
// método aplica su propia regla) y, si se aprueba, crear el comprobante.
// El monto se redondea a centavos para evitar valores como 73.80000001.
func (c *Caja) ProcesarPago(cedula, concepto string, monto float64, metodo MetodoPago) (*Pago, error) {
	if monto <= 0 {
		return nil, ErrMontoInvalido
	}
	if metodo == nil {
		return nil, ErrMetodoNulo
	}
	if err := metodo.Autorizar(monto); err != nil {
		return nil, err // el error ya explica el motivo del rechazo
	}
	c.contador++
	p := &Pago{
		id:       fmt.Sprintf("PAG-%04d", c.contador), // %04d rellena con ceros: 0001
		cedula:   cedula,
		concepto: concepto,
		monto:    math.Round(monto*100) / 100,
		metodo:   metodo.Nombre(),
		fecha:    time.Now(),
	}
	c.pagos = append(c.pagos, p)
	return p, nil
}

// BuscarPago devuelve el pago con ese comprobante.
func (c *Caja) BuscarPago(id string) (*Pago, error) {
	id = strings.ToUpper(strings.TrimSpace(id))
	for _, p := range c.pagos {
		if p.id == id {
			return p, nil
		}
	}
	return nil, fmt.Errorf("%w: %s", ErrPagoNoEncontrado, id)
}

// ReembolsarPago devuelve el dinero de un pago. No se puede reembolsar dos veces.
func (c *Caja) ReembolsarPago(id string) error {
	p, err := c.BuscarPago(id)
	if err != nil {
		return err
	}
	if p.reembolsado {
		return ErrPagoYaReembolsado
	}
	p.reembolsado = true
	return nil
}

// PagosDeUsuario devuelve los pagos de un cliente, del más antiguo al más reciente.
func (c *Caja) PagosDeUsuario(cedula string) []*Pago {
	lista := []*Pago{}
	for _, p := range c.pagos {
		if p.cedula == cedula {
			lista = append(lista, p)
		}
	}
	return lista
}

// TotalCobrado suma los pagos que no fueron reembolsados y devuelve
// también cuántos son. Lo usa el reporte de administración del sitio web.
func (c *Caja) TotalCobrado() (float64, int) {
	total, cantidad := 0.0, 0
	for _, p := range c.pagos {
		if !p.Reembolsado() {
			total += p.Monto()
			cantidad++
		}
	}
	return math.Round(total*100) / 100, cantidad
}
