package main

import (
	"fmt"
	"os"

	"sistema-de-e-commerce/carrito"
	"sistema-de-e-commerce/catalogo"
	"sistema-de-e-commerce/pagos"
	"sistema-de-e-commerce/pedidos"
	"sistema-de-e-commerce/soporte"
	"sistema-de-e-commerce/suplementos"
	"sistema-de-e-commerce/suscripciones"
	"sistema-de-e-commerce/usuarios"
)

// ClaveAdministrador protege el panel de administración del gimnasio.
const ClaveAdministrador = "admin123"

// Aplicacion reúne un objeto de cada paquete del sistema y la sesión del
// cliente que está usando la terminal. Los menús (archivos menu_*.go) son
// métodos de esta estructura: piden datos, llaman a los paquetes y muestran
// el resultado, pero no contienen reglas del negocio.
type Aplicacion struct {
	consola    *Consola                    // lee lo que escribe el usuario
	registro   *usuarios.Registro          // paquete usuarios
	catalogo   *catalogo.Catalogo          // paquete catalogo
	inventario *suplementos.Inventario     // paquete suplementos
	caja       *pagos.Caja                 // paquete pagos
	pedidos    *pedidos.GestorPedidos      // paquete pedidos
	membresias *suscripciones.Gestor       // paquete suscripciones
	mesa       *soporte.MesaAyuda          // paquete soporte
	carritos   map[string]*carrito.Carrito // paquete carrito: un carrito por cédula
	sesion     *usuarios.Usuario           // cliente que inició sesión (nil si nadie)
}

// NuevaAplicacion crea todos los objetos y carga los datos de ejemplo.
// La caja de pagos se comparte: la usan los pedidos y las suscripciones.
func NuevaAplicacion() (*Aplicacion, error) {
	caja := pagos.NuevaCaja()

	gestorPedidos, err := pedidos.NuevoGestorPedidos(caja)
	if err != nil {
		return nil, err
	}
	gestorMembresias, err := suscripciones.NuevoGestor(caja)
	if err != nil {
		return nil, err
	}

	app := &Aplicacion{
		consola:    NuevaConsola(os.Stdin),
		registro:   usuarios.NuevoRegistro(),
		catalogo:   catalogo.NuevoCatalogo(),
		inventario: suplementos.NuevoInventario(),
		caja:       caja,
		pedidos:    gestorPedidos,
		membresias: gestorMembresias,
		mesa:       soporte.NuevaMesaAyuda(),
		carritos:   make(map[string]*carrito.Carrito),
	}
	if err := app.cargarDatosDemo(); err != nil {
		return nil, fmt.Errorf("datos de ejemplo: %w", err)
	}
	return app, nil
}

// cargarDatosDemo registra un cliente de prueba, artículos y suplementos
// para que el sistema tenga información desde el primer momento.
// Cada alta puede fallar (por ejemplo, si una validación cambia), por eso
// se revisa el error de cada una y se indica qué dato falló.
func (a *Aplicacion) cargarDatosDemo() error {
	if _, err := a.registro.RegistrarUsuario("1104116081", "Bryan Mereci", "prueba1@correo.com", "clave123"); err != nil {
		return fmt.Errorf("usuario de prueba: %w", err)
	}

	// Slice de structs anónimos: una forma compacta de escribir una tabla de datos.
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
		{"A002", "Tomatodo 1 litro", "accesorios", 9.90, 60},
		{"A003", "Cinturón de levantamiento", "accesorios", 28.00, 10},
	}
	for _, d := range articulos {
		if _, err := a.catalogo.AgregarProducto(d.codigo, d.nombre, d.categoria, d.precio, d.stock); err != nil {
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
		{"S005", "BCAA 250 g", "aminoacidos", "limón", 27.00, 10, "2027-01-20"},
	}
	for _, d := range sups {
		if _, err := a.inventario.AgregarSuplemento(d.codigo, d.nombre, d.tipo, d.sabor, d.precio, d.stock, d.vence); err != nil {
			return fmt.Errorf("suplemento %s: %w", d.codigo, err)
		}
	}
	return nil
}

// carritoDeSesion devuelve el carrito del cliente que inició sesión;
// si todavía no tiene uno, lo crea y lo guarda en el map de carritos.
func (a *Aplicacion) carritoDeSesion() (*carrito.Carrito, error) {
	cedula := a.sesion.Cedula()
	if c, existe := a.carritos[cedula]; existe {
		return c, nil
	}
	c, err := carrito.NuevoCarrito(cedula)
	if err != nil {
		return nil, err
	}
	a.carritos[cedula] = c
	return c, nil
}

// buscarVendible busca un código primero en el catálogo y luego en el
// inventario de suplementos. Devuelve el producto como la interfaz
// carrito.Vendible, sin importar de qué clase concreta sea.
// Solo se devuelve el producto cuando no hubo error, para no entregar
// nunca una interfaz que contenga un puntero nulo.
func (a *Aplicacion) buscarVendible(codigo string) (carrito.Vendible, error) {
	articulo, errArticulo := a.catalogo.BuscarProducto(codigo)
	if errArticulo == nil {
		return articulo, nil
	}
	suplemento, errSuplemento := a.inventario.BuscarSuplemento(codigo)
	if errSuplemento == nil {
		return suplemento, nil
	}
	return nil, fmt.Errorf("no existe un producto con el código %q", codigo)
}
