package main

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"fitmarket/carrito"
	"fitmarket/catalogo"
	"fitmarket/suplementos"
)

// ---------- catalogo: ropa, calzado y accesorios ----------

type solicitudArticulo struct {
	Codigo    string  `json:"codigo"`
	Nombre    string  `json:"nombre"`
	Categoria string  `json:"categoria"`
	Precio    float64 `json:"precio"`
	Stock     int     `json:"stock"`
}

type solicitudPrecio struct {
	Precio float64 `json:"precio"`
}

// filtrarProductos — GET /api/articulos?categoria=ropa&precio_max=20
//
// Los dos filtros son opcionales y se combinan en un solo criterio que se
// pasa a Catalogo.FiltrarProductos (método que recibe una función).
func (s *Servidor) filtrarProductos(w http.ResponseWriter, r *http.Request) {
	categoria := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("categoria")))

	precioMax := 0.0
	if texto := r.URL.Query().Get("precio_max"); texto != "" {
		valor, err := strconv.ParseFloat(texto, 64)
		if err != nil || valor <= 0 {
			escribirError(w, fmt.Errorf("%w: precio_max=%q", ErrParametroInvalido, texto))
			return
		}
		precioMax = valor
	}

	criterio := func(a *catalogo.Articulo) bool {
		if categoria != "" && a.Categoria() != categoria {
			return false
		}
		if precioMax > 0 && a.Precio() > precioMax {
			return false
		}
		return true
	}
	escribirJSON(w, http.StatusOK, aListaArticulos(s.tienda.FiltrarProductos(criterio)))
}

// consultarProducto — GET /api/articulos/{codigo}
func (s *Servidor) consultarProducto(w http.ResponseWriter, r *http.Request) {
	a, err := s.tienda.ConsultarProducto(r.PathValue("codigo"))
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, aArticuloJSON(a))
}

// agregarProducto — POST /api/articulos (uso de la administración)
func (s *Servidor) agregarProducto(w http.ResponseWriter, r *http.Request) {
	var d solicitudArticulo
	if err := leerJSON(r, &d); err != nil {
		escribirError(w, err)
		return
	}
	a, err := catalogo.NuevoArticulo(d.Codigo, d.Nombre, d.Categoria, d.Precio, d.Stock)
	if err != nil {
		escribirError(w, err)
		return
	}
	if err := s.tienda.AgregarProducto(a); err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusCreated, aArticuloJSON(a))
}

// actualizarPrecio — PUT /api/articulos/{codigo}/precio  {"precio": 20}
// Catalogo.ActualizarPrecio usa el setter SetPrecio, que rechaza precios <= 0.
func (s *Servidor) actualizarPrecio(w http.ResponseWriter, r *http.Request) {
	var d solicitudPrecio
	if err := leerJSON(r, &d); err != nil {
		escribirError(w, err)
		return
	}
	a, err := s.tienda.ActualizarPrecio(r.PathValue("codigo"), d.Precio)
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, aArticuloJSON(a))
}

// ---------- suplementos ----------

type solicitudSuplemento struct {
	Codigo string  `json:"codigo"`
	Nombre string  `json:"nombre"`
	Tipo   string  `json:"tipo"`
	Sabor  string  `json:"sabor"`
	Precio float64 `json:"precio"`
	Stock  int     `json:"stock"`
	Vence  string  `json:"vence"`
}

// listarSuplementos — GET /api/suplementos?tipo=proteina (tipo es opcional)
func (s *Servidor) listarSuplementos(w http.ResponseWriter, r *http.Request) {
	tipo := r.URL.Query().Get("tipo")
	if tipo == "" {
		escribirJSON(w, http.StatusOK, aListaSuplementos(s.inventario.ListarSuplementos()))
		return
	}
	escribirJSON(w, http.StatusOK, aListaSuplementos(s.inventario.ListarPorTipo(tipo)))
}

// proximosAVencer — GET /api/suplementos/por-vencer?dias=30 (30 días por defecto)
func (s *Servidor) proximosAVencer(w http.ResponseWriter, r *http.Request) {
	dias := 30
	if texto := r.URL.Query().Get("dias"); texto != "" {
		valor, err := strconv.Atoi(texto)
		if err != nil || valor < 0 {
			escribirError(w, fmt.Errorf("%w: dias=%q", ErrParametroInvalido, texto))
			return
		}
		dias = valor
	}
	escribirJSON(w, http.StatusOK, aListaSuplementos(s.inventario.ProximosAVencer(dias)))
}

// consultarSuplemento — GET /api/suplementos/{codigo}
func (s *Servidor) consultarSuplemento(w http.ResponseWriter, r *http.Request) {
	sup, err := s.inventario.ConsultarSuplemento(r.PathValue("codigo"))
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, aSuplementoJSON(sup))
}

// agregarSuplemento — POST /api/suplementos (uso de la administración)
func (s *Servidor) agregarSuplemento(w http.ResponseWriter, r *http.Request) {
	var d solicitudSuplemento
	if err := leerJSON(r, &d); err != nil {
		escribirError(w, err)
		return
	}
	sup, err := suplementos.NuevoSuplemento(d.Codigo, d.Nombre, d.Tipo, d.Sabor, d.Precio, d.Stock, d.Vence)
	if err != nil {
		escribirError(w, err)
		return
	}
	if err := s.inventario.AgregarSuplemento(sup); err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusCreated, aSuplementoJSON(sup))
}

// ---------- Búsqueda común ----------

// productoVendible busca un código primero en el catálogo y luego en el
// inventario de suplementos, y lo devuelve como la interfaz carrito.Vendible.
// El que llama no necesita saber si es un artículo o un suplemento.
//
// Solo se devuelve el producto cuando no hay error, para no entregar nunca
// una interfaz que contenga un puntero nulo.
func (s *Servidor) productoVendible(codigo string) (carrito.Vendible, error) {
	a, err := s.tienda.ConsultarProducto(codigo)
	if err == nil {
		return a, nil
	}
	if !errors.Is(err, catalogo.ErrArticuloNoEncontrado) {
		return nil, err
	}
	sup, err := s.inventario.ConsultarSuplemento(codigo)
	if err == nil {
		return sup, nil
	}
	if errors.Is(err, suplementos.ErrSuplementoNoEncontrado) {
		return nil, fmt.Errorf("%w: %s", ErrProductoNoExiste, codigo)
	}
	return nil, err
}
