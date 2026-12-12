// Package suscripciones maneja las membresías del gimnasio:
// alta, consulta, renovación, cambio de plan y cancelación.
//
// Interfaz de este paquete:
//   - Plan: lo que debe ofrecer cualquier tipo de membresía.
//     La cumplen PlanMensual y PlanAnual.
//
// Clases (structs) de este paquete:
//   - PlanMensual y PlanAnual: los tipos de membresía.
//   - Suscripcion: la membresía de un cliente.
//   - Gestor: administra las suscripciones y las cobra con el paquete pagos.
package suscripciones

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"sistema-de-e-commerce/pagos"
)

// Errores del paquete.
var (
	ErrPlanInvalido         = errors.New("plan no válido (mensual, anual)")
	ErrPlanNulo             = errors.New("debe elegir un plan")
	ErrCajaNula             = errors.New("el gestor de suscripciones necesita una caja de pagos")
	ErrMismoPlan            = errors.New("la suscripción ya tiene ese plan")
	ErrSuscripcionActiva    = errors.New("el cliente ya tiene una suscripción activa")
	ErrSuscripcionCancelada = errors.New("la suscripción está cancelada")
	ErrSinSuscripcion       = errors.New("el cliente no tiene suscripción")
)

// =====================================================================
// INTERFAZ Plan y sus implementaciones
// =====================================================================

// Plan es la interfaz de los tipos de membresía. Suscripcion trabaja
// con un Plan sin saber si es mensual o anual. Para agregar un plan
// trimestral bastaría con crear otro struct con estos tres métodos.
type Plan interface {
	Nombre() string
	Precio() float64
	DuracionMeses() int
}

// PlanMensual es la membresía de un mes.
type PlanMensual struct{}

// Nombre devuelve "mensual".
func (PlanMensual) Nombre() string { return "mensual" }

// Precio devuelve el valor del plan mensual.
func (PlanMensual) Precio() float64 { return 35.00 }

// DuracionMeses devuelve 1.
func (PlanMensual) DuracionMeses() int { return 1 }

// PlanAnual es la membresía de doce meses, con precio preferencial.
type PlanAnual struct{}

// Nombre devuelve "anual".
func (PlanAnual) Nombre() string { return "anual" }

// Precio devuelve el valor del plan anual (equivale a 10 meses).
func (PlanAnual) Precio() float64 { return 350.00 }

// DuracionMeses devuelve 12.
func (PlanAnual) DuracionMeses() int { return 12 }

// PlanesDisponibles devuelve la lista de planes que ofrece el gimnasio.
func PlanesDisponibles() []Plan {
	return []Plan{PlanMensual{}, PlanAnual{}}
}

// PlanPorNombre convierte un texto ("mensual" o "anual") en su Plan.
func PlanPorNombre(nombre string) (Plan, error) {
	switch strings.ToLower(strings.TrimSpace(nombre)) {
	case "mensual":
		return PlanMensual{}, nil
	case "anual":
		return PlanAnual{}, nil
	default:
		return nil, fmt.Errorf("%w: %q", ErrPlanInvalido, nombre)
	}
}

// =====================================================================
// CLASE Suscripcion
// =====================================================================

// Suscripcion es la membresía de un cliente.
type Suscripcion struct {
	cedula    string
	plan      Plan
	inicio    time.Time
	vence     time.Time
	cancelada bool
}

// ---------- Getters ----------

// Cedula devuelve la cédula del socio.
func (s Suscripcion) Cedula() string { return s.cedula }

// Plan devuelve el plan contratado.
func (s Suscripcion) Plan() Plan { return s.plan }

// Inicio devuelve la fecha de alta.
func (s Suscripcion) Inicio() time.Time { return s.inicio }

// Vence devuelve la fecha de vencimiento.
func (s Suscripcion) Vence() time.Time { return s.vence }

// Cancelada indica si la membresía fue dada de baja.
func (s Suscripcion) Cancelada() bool { return s.cancelada }

// ---------- Setter ----------

// SetPlan cambia el plan para el siguiente periodo. Valida que exista un
// plan, que sea distinto al actual y que la suscripción no esté cancelada.
func (s *Suscripcion) SetPlan(p Plan) error {
	if p == nil {
		return ErrPlanNulo
	}
	if s.cancelada {
		return ErrSuscripcionCancelada
	}
	if p.Nombre() == s.plan.Nombre() {
		return ErrMismoPlan
	}
	s.plan = p
	return nil
}

// ---------- Comportamiento ----------

// EstaActiva indica si la membresía no está cancelada y aún no vence.
func (s Suscripcion) EstaActiva() bool {
	return !s.cancelada && time.Now().Before(s.vence)
}

// DiasRestantes calcula cuántos días faltan para el vencimiento.
func (s Suscripcion) DiasRestantes() int {
	if !s.EstaActiva() {
		return 0
	}
	return int(time.Until(s.vence).Hours() / 24)
}

// Estado devuelve "activa", "vencida" o "cancelada".
func (s Suscripcion) Estado() string {
	switch {
	case s.cancelada:
		return "cancelada"
	case s.EstaActiva():
		return "activa"
	default:
		return "vencida"
	}
}

// extender suma un periodo del plan. Si ya venció, el nuevo periodo
// empieza hoy; si sigue activa, se suma al final del periodo actual.
func (s *Suscripcion) extender() {
	base := s.vence
	if base.Before(time.Now()) {
		base = time.Now()
	}
	s.vence = base.AddDate(0, s.plan.DuracionMeses(), 0) // suma meses a la fecha
}

// String muestra la suscripción en una línea.
func (s Suscripcion) String() string {
	return fmt.Sprintf("Plan %s ($%.2f) | inicio %s | vence %s | %s | %d días restantes",
		s.plan.Nombre(), s.plan.Precio(), s.inicio.Format("2006-01-02"), s.vence.Format("2006-01-02"), s.Estado(), s.DiasRestantes())
}

// =====================================================================
// CLASE Gestor
// =====================================================================

// Gestor administra las suscripciones, indexadas por cédula, y cobra cada
// alta o renovación con la Caja del paquete pagos.
type Gestor struct {
	// MAP (cédula → suscripción): cada cliente tiene como máximo UNA membresía,
	// así que la cédula es una clave natural y la consulta es directa.
	suscripciones map[string]*Suscripcion
	caja          *pagos.Caja
}

// NuevoGestor crea un gestor que cobra con la caja indicada.
func NuevoGestor(caja *pagos.Caja) (*Gestor, error) {
	if caja == nil {
		return nil, ErrCajaNula
	}
	return &Gestor{suscripciones: make(map[string]*Suscripcion), caja: caja}, nil
}

// Suscribir cobra el plan y crea la membresía del cliente.
// Primero se valida todo lo que no cuesta dinero y al final se cobra;
// así nunca se cobra a alguien a quien luego no se le crea la membresía.
// Si el cliente tenía una suscripción vencida o cancelada, se reemplaza.
func (g *Gestor) Suscribir(cedula string, plan Plan, metodo pagos.MetodoPago) (*Suscripcion, *pagos.Pago, error) {
	if plan == nil {
		return nil, nil, ErrPlanNulo
	}
	if g.EsSocioActivo(cedula) {
		return nil, nil, ErrSuscripcionActiva
	}
	pago, err := g.caja.ProcesarPago(cedula, "membresía "+plan.Nombre(), plan.Precio(), metodo)
	if err != nil {
		return nil, nil, err
	}
	ahora := time.Now()
	s := &Suscripcion{cedula: cedula, plan: plan, inicio: ahora, vence: ahora.AddDate(0, plan.DuracionMeses(), 0)}
	g.suscripciones[cedula] = s
	return s, pago, nil
}

// BuscarSuscripcion devuelve la suscripción de un cliente.
func (g *Gestor) BuscarSuscripcion(cedula string) (*Suscripcion, error) {
	s, existe := g.suscripciones[cedula]
	if !existe {
		return nil, ErrSinSuscripcion
	}
	return s, nil
}

// RenovarSuscripcion cobra un periodo más del plan actual y extiende la fecha.
func (g *Gestor) RenovarSuscripcion(cedula string, metodo pagos.MetodoPago) (*pagos.Pago, error) {
	s, err := g.BuscarSuscripcion(cedula)
	if err != nil {
		return nil, err
	}
	if s.cancelada {
		return nil, ErrSuscripcionCancelada
	}
	pago, err := g.caja.ProcesarPago(cedula, "renovación "+s.plan.Nombre(), s.plan.Precio(), metodo)
	if err != nil {
		return nil, err
	}
	s.extender()
	return pago, nil
}

// CambiarPlan cambia el plan de la suscripción usando su setter.
func (g *Gestor) CambiarPlan(cedula string, plan Plan) error {
	s, err := g.BuscarSuscripcion(cedula)
	if err != nil {
		return err
	}
	return s.SetPlan(plan)
}

// CancelarSuscripcion da de baja la membresía.
func (g *Gestor) CancelarSuscripcion(cedula string) error {
	s, err := g.BuscarSuscripcion(cedula)
	if err != nil {
		return err
	}
	if s.cancelada {
		return ErrSuscripcionCancelada
	}
	s.cancelada = true
	return nil
}

// EsSocioActivo indica si el cliente tiene una membresía vigente.
// El programa principal lo usa para aplicar el descuento de socio.
func (g *Gestor) EsSocioActivo(cedula string) bool {
	s, existe := g.suscripciones[cedula]
	return existe && s.EstaActiva()
}

// SociosActivos cuenta cuántos clientes tienen la membresía vigente.
// Lo usa el reporte de administración del sitio web.
func (g *Gestor) SociosActivos() int {
	total := 0
	for _, s := range g.suscripciones {
		if s.EstaActiva() {
			total++
		}
	}
	return total
}
