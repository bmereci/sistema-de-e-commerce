package suplementos

// Pruebas unitarias del paquete suplementos.

import (
	"errors"
	"testing"
	"time"
)

// fecha devuelve una fecha relativa a hoy en el formato del paquete.
func fecha(dias int) string { return time.Now().AddDate(0, 0, dias).Format(FormatoFecha) }

func TestSuplementoVencidoNoSeVende(t *testing.T) {
	s, err := NuevoSuplemento("S900", "Pre-entreno", "preentreno", "limón", 38, 8, fecha(-10))
	if err != nil {
		t.Fatal(err)
	}
	if !s.EstaVencido() {
		t.Fatal("debería estar vencido")
	}
	// Polimorfismo: Suplemento redefine HayStock y DescontarStock.
	if s.HayStock(1) {
		t.Error("un suplemento vencido no debe tener stock vendible")
	}
	if err := s.DescontarStock(1); !errors.Is(err, ErrVencido) {
		t.Errorf("se esperaba ErrVencido, llegó %v", err)
	}
	if s.Stock() != 8 {
		t.Errorf("el stock no debe cambiar: %d", s.Stock())
	}
}

func TestSuplementoVigente(t *testing.T) {
	s, err := NuevoSuplemento("S901", "Creatina", "creatina", "natural", 30, 3, fecha(200))
	if err != nil {
		t.Fatal(err)
	}
	if !s.HayStock(3) || s.HayStock(4) {
		t.Error("HayStock no respeta las unidades disponibles")
	}
	if err := s.DescontarStock(2); err != nil || s.Stock() != 1 {
		t.Errorf("descontar: stock=%d err=%v", s.Stock(), err)
	}
}

func TestValidacionesDeSuplemento(t *testing.T) {
	casos := map[string]struct {
		tipo, vence string
		esperado    error
	}{
		"tipo inválido":  {"jarabe", fecha(30), ErrTipoInvalido},
		"fecha inválida": {"proteina", "31/12/2027", ErrFechaInvalida},
	}
	for nombre, c := range casos {
		t.Run(nombre, func(t *testing.T) {
			if _, err := NuevoSuplemento("S902", "Prueba", c.tipo, "x", 10, 1, c.vence); !errors.Is(err, c.esperado) {
				t.Errorf("se esperaba %v, llegó %v", c.esperado, err)
			}
		})
	}
}

func TestInventarioProximosAVencer(t *testing.T) {
	inv := NuevoInventario()
	cargas := []struct{ codigo, vence string }{{"S1", fecha(10)}, {"S2", fecha(400)}, {"S3", fecha(45)}}
	for _, c := range cargas {
		if _, err := inv.AgregarSuplemento(c.codigo, "Prod "+c.codigo, "proteina", "vainilla", 20, 5, c.vence); err != nil {
			t.Fatal(err)
		}
	}
	if n := len(inv.ProximosAVencer(60)); n != 2 {
		t.Errorf("se esperaban 2 por vencer en 60 días, llegaron %d", n)
	}
	if _, err := inv.AgregarSuplemento("S1", "Repetido", "proteina", "x", 1, 1, fecha(30)); !errors.Is(err, ErrSuplementoExiste) {
		t.Errorf("se esperaba ErrSuplementoExiste, llegó %v", err)
	}
}

