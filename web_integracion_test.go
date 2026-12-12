package main

// =====================================================================
// PRUEBAS DE INTEGRACIÓN
// =====================================================================
// Comprueban que las piezas funcionan JUNTAS: el servidor HTTP real
// (httptest.NewServer), las rutas, la serialización JSON y los 8 paquetes.
// Ejecutar: go test -run Integracion -v

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const cedulaBryan = "1104116081" // cliente de prueba cargado por NuevaAplicacion

// nuevoServidorDePrueba levanta un servidor con los datos de demostración
// en un puerto libre y devuelve un cliente para hablar con él.
func nuevoServidorDePrueba(t *testing.T) *ClienteAPI {
	t.Helper()
	api, srv := nuevoServidorConAcceso(t)
	if srv == nil {
		t.Fatal("no se creó el servidor")
	}
	return api
}

// nuevoServidorConAcceso hace lo mismo y además devuelve el Servidor, para
// las pruebas que revisan sus contadores. Se apaga al terminar la prueba.
func nuevoServidorConAcceso(t *testing.T) (*ClienteAPI, *Servidor) {
	t.Helper()
	app, err := NuevaAplicacion()
	if err != nil {
		t.Fatal(err)
	}
	srv, err := NuevoServidor(app, 0)
	if err != nil {
		t.Fatal(err)
	}
	manejador, err := srv.Rutas()
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(manejador)
	t.Cleanup(ts.Close)
	return NuevoClienteAPI(ts.URL), srv
}

// pedir hace la petición y falla la prueba si el código HTTP no es el esperado.
func pedir(t *testing.T, api *ClienteAPI, metodo, ruta string, cuerpo, destino any, esperado int) {
	t.Helper()
	var fallo respuestaError
	if destino == nil {
		destino = &fallo
	}
	estado, err := api.Enviar(metodo, ruta, cuerpo, destino)
	if err != nil {
		t.Fatalf("%s %s: %v", metodo, ruta, err)
	}
	if estado != esperado {
		t.Fatalf("%s %s: HTTP %d, se esperaba %d (%s)", metodo, ruta, estado, esperado, fallo.Error)
	}
}

// TestIntegracionFlujoDeCompra recorre la compra completa por HTTP.
func TestIntegracionFlujoDeCompra(t *testing.T) {
	api := nuevoServidorDePrueba(t)

	var u usuarioJSON
	pedir(t, api, "POST", "/api/login", map[string]string{"correo": "prueba1@correo.com", "clave": "clave123"}, &u, 200)
	if u.Cedula != cedulaBryan {
		t.Fatalf("login devolvió %+v", u)
	}

	var c carritoJSON
	pedir(t, api, "POST", "/api/usuarios/"+cedulaBryan+"/carrito", map[string]any{"codigo": "R001", "cantidad": 2}, &c, 200)
	pedir(t, api, "POST", "/api/usuarios/"+cedulaBryan+"/carrito", map[string]any{"codigo": "S001", "cantidad": 1}, &c, 200)
	if len(c.Items) != 2 || c.Total != 18.50*2+45 {
		t.Fatalf("carrito: %+v", c)
	}

	var p pedidoJSON
	pago := map[string]any{"metodo_pago": map[string]string{"tipo": "tarjeta", "numero": "4111111111111111", "titular": "Bryan Mereci"}}
	pedir(t, api, "POST", "/api/usuarios/"+cedulaBryan+"/pedidos", pago, &p, 201)
	if p.Total != 82 || p.Estado != "pagado" || p.Pago.Metodo != "tarjeta ****1111" {
		t.Errorf("pedido: %+v", p)
	}

	var a articuloJSON
	pedir(t, api, "GET", "/api/articulos/R001", nil, &a, 200)
	if a.Stock != 38 {
		t.Errorf("stock de R001 = %d, se esperaba 38", a.Stock)
	}
	pedir(t, api, "GET", "/api/usuarios/"+cedulaBryan+"/carrito", nil, &c, 200)
	if len(c.Items) != 0 {
		t.Error("el carrito debe quedar vacío después de comprar")
	}

	// Cancelar: el stock vuelve y el pago queda reembolsado.
	pedir(t, api, "DELETE", "/api/usuarios/"+cedulaBryan+"/pedidos/"+p.ID, nil, &p, 200)
	pedir(t, api, "GET", "/api/articulos/R001", nil, &a, 200)
	var pagosBryan []pagoJSON
	pedir(t, api, "GET", "/api/usuarios/"+cedulaBryan+"/pagos", nil, &pagosBryan, 200)
	if p.Estado != "cancelado" || a.Stock != 40 || len(pagosBryan) != 1 || !pagosBryan[0].Reembolsado {
		t.Errorf("cancelación: estado=%s stock=%d pagos=%+v", p.Estado, a.Stock, pagosBryan)
	}
}

// TestIntegracionCodigosHTTP verifica que cada tipo de error llegue con su código.
func TestIntegracionCodigosHTTP(t *testing.T) {
	api := nuevoServidorDePrueba(t)
	base := "/api/usuarios/" + cedulaBryan
	casos := []struct {
		nombre, metodo, ruta string
		cuerpo               any
		esperado             int
	}{
		{"registro con cédula corta", "POST", "/api/usuarios", solicitudRegistro{"123", "Angel Mereci", "angel@correo.com", "clave123"}, 400},
		{"correo ya registrado", "POST", "/api/usuarios", solicitudRegistro{"1012345678", "Angel Mereci", "prueba1@correo.com", "clave123"}, 409},
		{"clave incorrecta", "POST", "/api/login", map[string]string{"correo": "prueba1@correo.com", "clave": "mala"}, 401},
		{"usuario inexistente", "GET", "/api/usuarios/0000000000", nil, 404},
		{"artículo inexistente", "GET", "/api/articulos/Z999", nil, 404},
		{"precio_max no numérico", "GET", "/api/articulos?precio_max=abc", nil, 400},
		{"suplemento vencido", "POST", base + "/carrito", map[string]any{"codigo": "S003", "cantidad": 1}, 409},
		{"más unidades que el stock", "POST", base + "/carrito", map[string]any{"codigo": "A001", "cantidad": 99}, 409},
		{"producto inexistente al carrito", "POST", base + "/carrito", map[string]any{"codigo": "Z999", "cantidad": 1}, 404},
		{"comprar con carrito vacío", "POST", base + "/pedidos", map[string]any{"metodo_pago": map[string]string{"tipo": "efectivo"}}, 409},
		{"método de pago desconocido", "POST", base + "/pedidos", map[string]any{"metodo_pago": map[string]string{"tipo": "bitcoin"}}, 400},
		{"plan inexistente", "POST", base + "/suscripcion", map[string]any{"plan": "semanal", "metodo_pago": map[string]string{"tipo": "efectivo"}}, 400},
		{"admin sin clave", "GET", "/api/admin/pedidos", nil, 401},
		{"ruta inexistente", "GET", "/api/no-existe", nil, 404},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			var r respuestaError
			estado, err := api.Enviar(c.metodo, c.ruta, c.cuerpo, &r)
			if err != nil {
				t.Fatal(err)
			}
			if estado != c.esperado {
				t.Errorf("HTTP %d, se esperaba %d (%s)", estado, c.esperado, r.Error)
			}
			if r.Error == "" {
				t.Error("toda respuesta de error debe traer {\"error\": \"...\"}")
			}
		})
	}
}

// TestIntegracionPagoRechazado: tarjeta por más de $500 → 402 y nada cambia.
func TestIntegracionPagoRechazado(t *testing.T) {
	api := nuevoServidorDePrueba(t)
	base := "/api/usuarios/" + cedulaBryan
	pedir(t, api, "POST", base+"/carrito", map[string]any{"codigo": "C001", "cantidad": 9}, nil, 200) // 9 × 65 = 585
	tarjeta := map[string]any{"metodo_pago": map[string]string{"tipo": "tarjeta", "numero": "4111111111111111", "titular": "Bryan Mereci"}}
	pedir(t, api, "POST", base+"/pedidos", tarjeta, nil, 402)

	var a articuloJSON
	pedir(t, api, "GET", "/api/articulos/C001", nil, &a, 200)
	if a.Stock != 12 {
		t.Errorf("un pago rechazado no debe descontar stock: %d", a.Stock)
	}
	transferencia := map[string]any{"metodo_pago": map[string]string{"tipo": "transferencia", "banco": "Pichincha", "referencia": "778899"}}
	pedir(t, api, "POST", base+"/pedidos", transferencia, nil, 201)
}

// TestIntegracionSerializacionJSON comprueba el formato exacto del JSON
// (nombres de campos con las etiquetas `json:"..."`).
func TestIntegracionSerializacionJSON(t *testing.T) {
	api := nuevoServidorDePrueba(t)
	var crudo []map[string]any
	pedir(t, api, "GET", "/api/suplementos?tipo=proteina", nil, &crudo, 200)
	if len(crudo) != 1 {
		t.Fatalf("se esperaba 1 proteína, llegaron %d", len(crudo))
	}
	for _, campo := range []string{"codigo", "nombre", "tipo", "sabor", "precio", "stock", "vence", "vencido"} {
		if _, existe := crudo[0][campo]; !existe {
			t.Errorf("falta el campo JSON %q en %v", campo, crudo[0])
		}
	}

	// Ida y vuelta: Marshal → Unmarshal debe conservar los datos.
	original := metodoPagoJSON{Tipo: "transferencia", Banco: "Pichincha", Referencia: "778899"}
	datos, err := json.Marshal(original)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(datos), "numero") {
		t.Errorf("omitempty debe ocultar campos vacíos: %s", datos)
	}
	var copia metodoPagoJSON
	if err := json.Unmarshal(datos, &copia); err != nil || copia != original {
		t.Errorf("ida y vuelta JSON: %+v err=%v", copia, err)
	}
}

// TestIntegracionJSONMalFormado: un cuerpo roto responde 400, no tumba el servidor.
func TestIntegracionJSONMalFormado(t *testing.T) {
	app, err := NuevaAplicacion()
	if err != nil {
		t.Fatal(err)
	}
	srv, err := NuevoServidor(app, 0)
	if err != nil {
		t.Fatal(err)
	}
	h, err := srv.Rutas()
	if err != nil {
		t.Fatal(err)
	}
	// httptest.NewRecorder captura la respuesta sin abrir un puerto.
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/usuarios", strings.NewReader(`{"cedula": 17`))
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "JSON") {
		t.Errorf("HTTP %d %s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type = %q", ct)
	}
}

// TestIntegracionSitioWeb: la página principal se sirve desde la carpeta embebida.
func TestIntegracionSitioWeb(t *testing.T) {
	api := nuevoServidorDePrueba(t)
	for _, ruta := range []string{"/", "/app.js", "/estilos.css"} {
		resp, err := api.http.Get(api.base + ruta)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != 200 {
			t.Errorf("%s: HTTP %d", ruta, resp.StatusCode)
		}
	}
}

// TestIntegracionTodosLosServicios recorre los servicios que no aparecen
// en los flujos anteriores, para que cada ruta quede probada al menos una vez.
func TestIntegracionTodosLosServicios(t *testing.T) {
	api := nuevoServidorDePrueba(t)
	base := "/api/usuarios/" + cedulaBryan
	efectivo := map[string]string{"tipo": "efectivo"}

	// Cuenta
	var u usuarioJSON
	pedir(t, api, "PUT", base+"/correo", map[string]string{"correo": "bryanmereci@correo.com"}, &u, 200)
	if u.Correo != "bryanmereci@correo.com" {
		t.Errorf("correo: %+v", u)
	}
	pedir(t, api, "PUT", base+"/correo", map[string]string{"correo": "sin-arroba"}, nil, 400)

	// Carrito: agregar y quitar
	var c carritoJSON
	pedir(t, api, "POST", base+"/carrito", map[string]any{"codigo": "A002", "cantidad": 3}, &c, 200)
	pedir(t, api, "DELETE", base+"/carrito/A002", nil, &c, 200)
	if len(c.Items) != 0 {
		t.Errorf("quitar: %+v", c)
	}
	pedir(t, api, "DELETE", base+"/carrito/A002", nil, nil, 404)

	// Historial de pedidos (vacío → lista JSON vacía, no null)
	var historial []pedidoJSON
	pedir(t, api, "GET", base+"/pedidos", nil, &historial, 200)
	if historial == nil || len(historial) != 0 {
		t.Errorf("historial debe ser [] : %v", historial)
	}

	// Membresía: consultar sin tener, suscribir, renovar, cambiar plan, cancelar
	pedir(t, api, "GET", base+"/suscripcion", nil, nil, 404)
	pedir(t, api, "POST", base+"/suscripcion", map[string]any{"plan": "mensual", "metodo_pago": efectivo}, nil, 201)
	var op operacionConPagoJSON
	pedir(t, api, "POST", base+"/suscripcion/renovar", map[string]any{"metodo_pago": efectivo}, &op, 200)
	var s suscripcionJSON
	pedir(t, api, "PUT", base+"/suscripcion/plan", map[string]string{"plan": "anual"}, &s, 200)
	pedir(t, api, "PUT", base+"/suscripcion/plan", map[string]string{"plan": "anual"}, nil, 409)
	pedir(t, api, "DELETE", base+"/suscripcion", nil, &s, 200)
	pedir(t, api, "GET", base+"/suscripcion", nil, &s, 200)
	if s.Plan.Nombre != "anual" || s.Estado != "cancelada" {
		t.Errorf("membresía final: %+v", s)
	}

	// Administración
	admin := func(metodo, ruta string, cuerpo, destino any, esperado int) {
		t.Helper()
		codigo, err := enviarComoAdmin(api, metodo, ruta, cuerpo, destino)
		if err != nil || codigo != esperado {
			t.Fatalf("%s %s: HTTP %d (se esperaba %d) %v", metodo, ruta, codigo, esperado, err)
		}
	}
	var a articuloJSON
	admin("POST", "/api/admin/articulos", map[string]any{"codigo": "R004", "nombre": "Short deportivo", "categoria": "ropa", "precio": 15.5, "stock": 20}, &a, 201)
	admin("POST", "/api/admin/articulos", map[string]any{"codigo": "R004", "nombre": "Repetido", "categoria": "ropa", "precio": 1, "stock": 1}, nil, 409)
	admin("POST", "/api/admin/articulos/R004/reponer", map[string]int{"cantidad": 5}, &a, 200)
	if a.Stock != 25 {
		t.Errorf("reponer: %+v", a)
	}
	var sup suplementoJSON
	admin("POST", "/api/admin/suplementos", map[string]any{"codigo": "S006", "nombre": "Glutamina", "tipo": "aminoacidos",
		"sabor": "natural", "precio": 22, "stock": 10, "vence": "2030-01-01"}, &sup, 201)
	var porVencer []suplementoJSON
	admin("GET", "/api/admin/suplementos/por-vencer?dias=36500", nil, &porVencer, 200)
	if len(porVencer) < 6 {
		t.Errorf("por vencer en 100 años deberían estar todos: %d", len(porVencer))
	}
	admin("GET", "/api/admin/suplementos/por-vencer?dias=-1", nil, nil, 400)

	var tk ticketJSON
	pedir(t, api, "POST", base+"/tickets", map[string]string{"tipo": "queja", "mensaje": "La ducha no tiene agua caliente"}, &tk, 201)
	var abiertos []ticketJSON
	admin("GET", "/api/admin/tickets?estado=abierto", nil, &abiertos, 200)
	if len(abiertos) != 1 {
		t.Errorf("tickets abiertos: %d", len(abiertos))
	}
	admin("PUT", "/api/admin/tickets/"+tk.ID+"/cerrar", nil, &tk, 200)
	admin("PUT", "/api/admin/tickets/"+tk.ID+"/cerrar", nil, nil, 409)
	admin("GET", "/api/admin/tickets?estado=perdido", nil, nil, 400)

	// Estadísticas (no requieren clave)
	var e estadisticasJSON
	pedir(t, api, "GET", "/api/estadisticas", nil, &e, 200)
	if e.PeticionesTotales < 20 || e.GoroutinesActivas < 1 {
		t.Errorf("estadísticas: %+v", e)
	}
}

// TestIntegracionSimulador ejecuta el simulador de la terminal contra un
// servidor de prueba: 12 compradores para los 5 guantes.
func TestIntegracionSimulador(t *testing.T) {
	api := nuevoServidorDePrueba(t)
	if err := SimularCompras(api.base, 12, "A001"); err != nil {
		t.Fatal(err)
	}
	var a articuloJSON
	pedir(t, api, "GET", "/api/articulos/A001", nil, &a, 200)
	if a.Stock != 0 {
		t.Errorf("stock final %d", a.Stock)
	}
	if err := SimularCompras(api.base, 3, "Z999"); err == nil {
		t.Error("producto inexistente: se esperaba error")
	}
	if err := SimularCompras(api.base, 0, "A001"); err == nil {
		t.Error("0 clientes: se esperaba error")
	}
}
