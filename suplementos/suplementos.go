// Package suplementos maneja los suplementos alimenticios de la tienda:
// proteínas, creatina, pre-entrenos, vitaminas y aminoácidos.
//
// Clases (structs) de este paquete:
//   - Suplemento: incrusta a catalogo.Producto y agrega tipo, sabor y
//     fecha de vencimiento. Un suplemento vencido no se puede vender.
//   - Inventario: guarda los suplementos y permite buscarlos, listarlos
//     por tipo y detectar los que están por vencer.
package suplementos

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"sistema-de-e-commerce/catalogo" // se reutiliza la clase base Producto
)

// FormatoFecha indica cómo se escriben las fechas: año-mes-día.
// En Go el formato se describe con la fecha de referencia 2006-01-02.
const FormatoFecha = "2006-01-02"

// Errores del paquete.
var (
	ErrTipoInvalido           = errors.New("tipo no válido (proteina, creatina, preentreno, vitaminas, aminoacidos)")
	ErrFechaInvalida          = errors.New("la fecha debe tener el formato AAAA-MM-DD")
	ErrVencido                = errors.New("el suplemento está vencido y no se puede vender")
	ErrSuplementoExiste       = errors.New("ya existe un suplemento con ese código")
	ErrSuplementoNoEncontrado = errors.New("suplemento no encontrado")
)

// tiposValidos funciona como un conjunto de los tipos permitidos.
var tiposValidos = map[string]bool{
	"proteina": true, "creatina": true, "preentreno": true, "vitaminas": true, "aminoacidos": true,
}

// =====================================================================
// CLASE Suplemento (incrusta a catalogo.Producto)
// =====================================================================

// Suplemento es un producto alimenticio. Al incrustar catalogo.Producto
// recibe código, nombre, precio, stock y sus métodos. Además tiene tipo,
// sabor y fecha de vencimiento, y cambia el comportamiento de HayStock y
// DescontarStock para no vender productos vencidos.
type Suplemento struct {
	catalogo.Producto
	tipo  string    // proteina, creatina, preentreno, vitaminas o aminoacidos
	sabor string    // chocolate, vainilla, natural...
	vence time.Time // fecha de vencimiento
}

// NuevoSuplemento crea un suplemento. vence se escribe como AAAA-MM-DD.
func NuevoSuplemento(codigo, nombre, tipo, sabor string, precio float64, cantidad int, vence string) (*Suplemento, error) {
	base, err := catalogo.NuevoProducto(codigo, nombre, precio, cantidad)
	if err != nil {
		return nil, err
	}
	s := &Suplemento{Producto: *base}
	if err := s.SetTipo(tipo); err != nil {
		return nil, err
	}
	s.SetSabor(sabor)
	if err := s.SetVence(vence); err != nil {
		return nil, err
	}
	return s, nil
}

// ---------- Getters ----------

// Tipo devuelve el tipo de suplemento.
func (s Suplemento) Tipo() string { return s.tipo }

// Sabor devuelve el sabor.
func (s Suplemento) Sabor() string { return s.sabor }

// Vence devuelve la fecha de vencimiento.
func (s Suplemento) Vence() time.Time { return s.vence }

// ---------- Setters ----------

// SetTipo cambia el tipo; solo acepta los tipos válidos.
func (s *Suplemento) SetTipo(tipo string) error {
	tipo = strings.ToLower(strings.TrimSpace(tipo))
	if !tiposValidos[tipo] {
		return ErrTipoInvalido
	}
	s.tipo = tipo
	return nil
}

// SetSabor cambia el sabor. Si llega vacío se guarda "natural",
// por eso este setter no necesita devolver error.
func (s *Suplemento) SetSabor(sabor string) {
	sabor = strings.TrimSpace(sabor)
	if sabor == "" {
		sabor = "natural"
	}
	s.sabor = sabor
}

// SetVence convierte el texto AAAA-MM-DD en fecha. time.Parse devuelve
// un error si el texto no tiene ese formato; en ese caso no se cambia nada.
func (s *Suplemento) SetVence(fecha string) error {
	f, err := time.Parse(FormatoFecha, strings.TrimSpace(fecha))
	if err != nil {
		return fmt.Errorf("%w: %q", ErrFechaInvalida, fecha)
	}
	s.vence = f
	return nil
}

// ---------- Comportamiento propio ----------

// EstaVencido indica si la fecha de vencimiento ya pasó.
func (s Suplemento) EstaVencido() bool { return time.Now().After(s.vence) }

// HayStock "reemplaza" al método del Producto incrustado: además de
// revisar las unidades, revisa que el suplemento no esté vencido.
// s.Producto.HayStock llama al método original de la clase base.
func (s Suplemento) HayStock(cantidad int) bool {
	return !s.EstaVencido() && s.Producto.HayStock(cantidad)
}

// DescontarStock también se reemplaza: primero revisa el vencimiento y,
// si todo está bien, delega en el método de la clase base.
func (s *Suplemento) DescontarStock(cantidad int) error {
	if s.EstaVencido() {
		return fmt.Errorf("%w: %s", ErrVencido, s.Nombre())
	}
	return s.Producto.DescontarStock(cantidad)
}

// String muestra el suplemento en una línea.
func (s Suplemento) String() string {
	estado := ""
	if s.EstaVencido() {
		estado = "  [VENCIDO]"
	}
	return fmt.Sprintf("%-5s %-26s %-11s %-13s $%7.2f  stock: %-3d vence: %s%s",
		s.Codigo(), s.Nombre(), s.tipo, s.sabor, s.Precio(), s.Stock(), s.vence.Format(FormatoFecha), estado)
}

// =====================================================================
// CLASE Inventario
// =====================================================================

// Inventario guarda todos los suplementos, usando el código como clave.
type Inventario struct {
	// MAP (código → suplemento), por la misma razón que el catálogo: búsqueda
	// directa por código y control de códigos repetidos.
	suplementos map[string]*Suplemento
}

// NuevoInventario crea un inventario vacío.
func NuevoInventario() *Inventario {
	return &Inventario{suplementos: make(map[string]*Suplemento)}
}

// AgregarSuplemento crea un suplemento y lo guarda; no permite códigos repetidos.
func (inv *Inventario) AgregarSuplemento(codigo, nombre, tipo, sabor string, precio float64, cantidad int, vence string) (*Suplemento, error) {
	nuevo, err := NuevoSuplemento(codigo, nombre, tipo, sabor, precio, cantidad, vence)
	if err != nil {
		return nil, err
	}
	if _, existe := inv.suplementos[nuevo.Codigo()]; existe {
		return nil, fmt.Errorf("%w: %s", ErrSuplementoExiste, nuevo.Codigo())
	}
	inv.suplementos[nuevo.Codigo()] = nuevo
	return nuevo, nil
}

// BuscarSuplemento devuelve el suplemento con ese código.
func (inv *Inventario) BuscarSuplemento(codigo string) (*Suplemento, error) {
	codigo = strings.ToUpper(strings.TrimSpace(codigo))
	s, existe := inv.suplementos[codigo]
	if !existe {
		return nil, fmt.Errorf("%w: %s", ErrSuplementoNoEncontrado, codigo)
	}
	return s, nil
}

// ListarSuplementos devuelve todos los suplementos ordenados por código.
func (inv *Inventario) ListarSuplementos() []*Suplemento {
	return inv.filtrar(func(*Suplemento) bool { return true })
}

// ListarPorTipo devuelve los suplementos de un tipo (proteina, creatina...).
func (inv *Inventario) ListarPorTipo(tipo string) []*Suplemento {
	tipo = strings.ToLower(strings.TrimSpace(tipo))
	return inv.filtrar(func(s *Suplemento) bool { return s.tipo == tipo })
}

// ProximosAVencer devuelve los suplementos que vencen dentro de los días
// indicados (incluye los ya vencidos), para que la administración los retire.
func (inv *Inventario) ProximosAVencer(dias int) []*Suplemento {
	limite := time.Now().AddDate(0, 0, dias) // fecha de hoy + días
	return inv.filtrar(func(s *Suplemento) bool { return s.vence.Before(limite) })
}

// filtrar es un método privado que recorre el inventario, se queda con
// los suplementos que cumplen el criterio y los ordena por código.
func (inv *Inventario) filtrar(criterio func(*Suplemento) bool) []*Suplemento {
	resultado := []*Suplemento{}
	for _, s := range inv.suplementos {
		if criterio(s) {
			resultado = append(resultado, s)
		}
	}
	sort.Slice(resultado, func(i, j int) bool { return resultado[i].Codigo() < resultado[j].Codigo() })
	return resultado
}
