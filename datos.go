package main

import (
	"fmt"

	"fitmarket/catalogo"
	"fitmarket/suplementos"
	"fitmarket/usuarios"
)

// cargarDatosDemo crea un usuario de prueba, artículos y suplementos para que
// la aplicación se pueda usar apenas se inicia. Devuelve el primer error que
// encuentre, con el código del producto que falló para ubicarlo rápido.
func cargarDatosDemo(registro *usuarios.Registro, tienda *catalogo.Catalogo, inventario *suplementos.Inventario) error {
	ana, err := usuarios.NuevoUsuario("1712345678", "Ana Pérez", "ana@correo.com", "clave123")
	if err != nil {
		return fmt.Errorf("usuario de prueba: %w", err)
	}
	if err := registro.RegistrarUsuario(ana); err != nil {
		return fmt.Errorf("usuario de prueba: %w", err)
	}

	articulos := []struct {
		codigo, nombre, categoria string
		precio                    float64
		stock                     int
	}{
		{"R001", "Camiseta dry-fit", "ropa", 18.50, 40},
		{"R002", "Licra deportiva", "ropa", 24.00, 30},
		{"R003", "Sudadera con capucha", "ropa", 32.00, 15},
		{"C001", "Zapatillas de entrenamiento", "calzado", 65.00, 12},
		{"A001", "Guantes de gimnasio", "accesorios", 12.00, 5},
		{"A002", "Tomatodo 1 L", "accesorios", 9.90, 60},
		{"A003", "Cinturón de levantamiento", "accesorios", 28.00, 10},
	}
	for _, d := range articulos {
		a, err := catalogo.NuevoArticulo(d.codigo, d.nombre, d.categoria, d.precio, d.stock)
		if err != nil {
			return fmt.Errorf("artículo %s: %w", d.codigo, err)
		}
		if err := tienda.AgregarProducto(a); err != nil {
			return fmt.Errorf("artículo %s: %w", d.codigo, err)
		}
	}

	sups := []struct {
		codigo, nombre, tipo, sabor string
		precio                      float64
		stock                       int
		vence                       string
	}{
		{"S001", "Whey Protein 2 lb", "proteina", "chocolate", 45.00, 15, "2027-12-31"},
		{"S002", "Creatina 300 g", "creatina", "natural", 30.00, 20, "2027-06-30"},
		{"S003", "Pre-entreno Blast", "preentreno", "frutos rojos", 38.00, 8, "2025-01-31"}, // vencido a propósito
		{"S004", "Multivitamínico 60 caps", "vitaminas", "natural", 15.00, 25, "2027-03-15"},
	}
	for _, d := range sups {
		s, err := suplementos.NuevoSuplemento(d.codigo, d.nombre, d.tipo, d.sabor, d.precio, d.stock, d.vence)
		if err != nil {
			return fmt.Errorf("suplemento %s: %w", d.codigo, err)
		}
		if err := inventario.AgregarSuplemento(s); err != nil {
			return fmt.Errorf("suplemento %s: %w", d.codigo, err)
		}
	}
	return nil
}
