package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"fitmarket/catalogo"
	"fitmarket/pagos"
	"fitmarket/pedidos"
	"fitmarket/soporte"
	"fitmarket/suplementos"
	"fitmarket/suscripciones"
	"fitmarket/usuarios"
)

// nuevoServidorDePrueba arma un servidor con los 8 paquetes, un usuario,
// dos artículos y dos suplementos (uno vencido).
func nuevoServidorDePrueba(t *testing.T) *httptest.Server {
	t.Helper()
	reg := usuarios.NuevoRegistro()
	tienda := catalogo.NuevoCatalogo()
	inv := suplementos.NuevoInventario()
	proc := pagos.NuevoProcesador()

	u, err := usuarios.NuevoUsuario("1712345678", "Ana Pérez", "ana@correo.com", "clave123")
	if err != nil {
		t.Fatal(err)
	}
	if err := reg.RegistrarUsuario(u); err != nil {
		t.Fatal(err)
	}
	for _, d := range []struct {
		c, n, cat string
		p         float64
		s         int
	}{{"R001", "Camiseta", "ropa", 18.5, 40}, {"A001", "Guantes", "accesorios", 12, 5}} {
		a, err := catalogo.NuevoArticulo(d.c, d.n, d.cat, d.p, d.s)
		if err != nil {
			t.Fatal(err)
		}
		if err := tienda.AgregarProducto(a); err != nil {
			t.Fatal(err)
		}
	}
	for _, d := range []struct{ c, n, tipo, vence string }{{"S001", "Proteína", "proteina", "2099-12-31"}, {"S003", "Pre-entreno", "preentreno", "2020-01-01"}} {
		s, err := suplementos.NuevoSuplemento(d.c, d.n, d.tipo, "natural", 40, 10, d.vence)
		if err != nil {
			t.Fatal(err)
		}
		if err := inv.AgregarSuplemento(s); err != nil {
			t.Fatal(err)
		}
	}

	membresias, err := suscripciones.NuevoGestor(proc)
	if err != nil {
		t.Fatal(err)
	}
	gp, err := pedidos.NuevoGestorPedidos(proc, membresias)
	if err != nil {
		t.Fatal(err)
	}
	srv, err := NuevoServidor(Componentes{Registro: reg, Catalogo: tienda, Inventario: inv, Pagos: proc,
		Membresias: membresias, Pedidos: gp, Soporte: soporte.NuevaMesaAyuda()})
	if err != nil {
		t.Fatal(err)
	}
	h, err := srv.Handler()
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(h)
	t.Cleanup(ts.Close)
	return ts
}

// TestServicios recorre los 35 servicios en el orden en que los usaría un
// cliente real y comprueba el código HTTP y un fragmento de la respuesta.
func TestServicios(t *testing.T) {
	ts := nuevoServidorDePrueba(t)
	const u = "/api/usuarios/1712345678"

	pasos := []struct {
		nombre, metodo, ruta, cuerpo string
		codigo                       int
		contiene                     string
	}{
		// usuarios
		{"registrar", "POST", "/api/usuarios", `{"cedula":"0912345678","nombre":"Luis","correo":"luis@correo.com","clave":"secreta1"}`, 201, `"luis@correo.com"`},
		{"registrar duplicado", "POST", "/api/usuarios", `{"cedula":"0912345678","nombre":"Luis","correo":"otro@correo.com","clave":"secreta1"}`, 409, "ya existe"},
		{"cédula corta", "POST", "/api/usuarios", `{"cedula":"123","nombre":"X","correo":"x@correo.com","clave":"secreta1"}`, 400, "10 dígitos"},
		{"JSON inválido", "POST", "/api/usuarios", `{"cedula":`, 400, "JSON"},
		{"login correcto", "POST", "/api/login", `{"correo":"ana@correo.com","clave":"clave123"}`, 200, "Ana Pérez"},
		{"login incorrecto", "POST", "/api/login", `{"correo":"ana@correo.com","clave":"mala"}`, 401, "incorrectos"},
		{"consultar usuario", "GET", u, "", 200, "1712345678"},
		{"usuario inexistente", "GET", "/api/usuarios/0000000000", "", 404, "no encontrado"},
		{"actualizar correo", "PUT", u + "/correo", `{"correo":"ana.perez@correo.com"}`, 200, "ana.perez@correo.com"},
		{"correo de otro usuario", "PUT", u + "/correo", `{"correo":"luis@correo.com"}`, 409, "ya está registrado"},
		{"correo inválido", "PUT", u + "/correo", `{"correo":"sin-arroba"}`, 400, "no es válido"},

		// catalogo
		{"listar artículos", "GET", "/api/articulos", "", 200, "R001"},
		{"filtrar por precio", "GET", "/api/articulos?precio_max=15", "", 200, "A001"},
		{"filtro inválido", "GET", "/api/articulos?precio_max=abc", "", 400, "precio_max"},
		{"consultar artículo", "GET", "/api/articulos/r001", "", 200, "Camiseta"},
		{"artículo inexistente", "GET", "/api/articulos/X999", "", 404, "no encontrado"},
		{"agregar artículo", "POST", "/api/articulos", `{"codigo":"C001","nombre":"Zapatillas","categoria":"calzado","precio":65,"stock":3}`, 201, "C001"},
		{"categoría inválida", "POST", "/api/articulos", `{"codigo":"Z1","nombre":"X","categoria":"comida","precio":5,"stock":1}`, 400, "categoría"},
		{"actualizar precio", "PUT", "/api/articulos/R001/precio", `{"precio":20}`, 200, `"precio":20`},
		{"precio negativo", "PUT", "/api/articulos/R001/precio", `{"precio":-5}`, 400, "mayor que cero"},

		// suplementos
		{"listar suplementos", "GET", "/api/suplementos", "", 200, "S001"},
		{"suplementos por tipo", "GET", "/api/suplementos?tipo=proteina", "", 200, "S001"},
		{"por vencer", "GET", "/api/suplementos/por-vencer?dias=30", "", 200, "S003"},
		{"consultar suplemento", "GET", "/api/suplementos/S001", "", 200, "Proteína"},
		{"agregar suplemento", "POST", "/api/suplementos", `{"codigo":"S009","nombre":"BCAA","tipo":"aminoacidos","sabor":"limón","precio":25,"stock":5,"vence":"2099-01-01"}`, 201, "S009"},
		{"fecha inválida", "POST", "/api/suplementos", `{"codigo":"S010","nombre":"X","tipo":"proteina","precio":5,"stock":1,"vence":"31/12/2099"}`, 400, "AAAA-MM-DD"},

		// carrito
		{"carrito vacío", "GET", u + "/carrito", "", 200, `"total":0`},
		{"pedido con carrito vacío", "POST", u + "/pedidos", `{"metodo_pago":"tarjeta"}`, 409, "vacío"},
		{"agregar artículo", "POST", u + "/carrito", `{"codigo":"R001","cantidad":2}`, 200, `"total":40`},
		{"agregar suplemento", "POST", u + "/carrito", `{"codigo":"S001","cantidad":1}`, 200, `"total":80`},
		{"agregar vencido", "POST", u + "/carrito", `{"codigo":"S003","cantidad":1}`, 409, "vencido"},
		{"sin stock", "POST", u + "/carrito", `{"codigo":"A001","cantidad":50}`, 409, "no hay unidades"},
		{"producto inexistente", "POST", u + "/carrito", `{"codigo":"X999","cantidad":1}`, 404, "no existe"},
		{"quitar", "DELETE", u + "/carrito/S001", "", 200, `"total":40`},
		{"quitar ausente", "DELETE", u + "/carrito/A001", "", 404, "no está en el carrito"},

		// suscripciones (antes del pedido, para probar el descuento de socio)
		{"planes", "GET", "/api/planes", "", 200, "anual"},
		{"sin suscripción", "GET", u + "/suscripcion", "", 404, "no tiene suscripción"},
		{"plan inválido", "POST", u + "/suscripcion", `{"plan":"trimestral","metodo_pago":"tarjeta"}`, 400, "plan no válido"},
		{"método inválido", "POST", u + "/suscripcion", `{"plan":"mensual","metodo_pago":"bitcoin"}`, 400, "método de pago"},
		{"suscribir", "POST", u + "/suscripcion", `{"plan":"mensual","metodo_pago":"tarjeta"}`, 201, `"id":"PAG-0001"`},
		{"suscribir otra vez", "POST", u + "/suscripcion", `{"plan":"anual","metodo_pago":"tarjeta"}`, 409, "activa"},
		{"consultar suscripción", "GET", u + "/suscripcion", "", 200, "mensual"},
		{"cambiar plan", "PUT", u + "/suscripcion/plan", `{"plan":"anual"}`, 200, `"nombre":"anual"`},
		{"mismo plan", "PUT", u + "/suscripcion/plan", `{"plan":"anual"}`, 409, "ya tiene ese plan"},
		{"renovar", "POST", u + "/suscripcion/renovar", `{"metodo_pago":"efectivo"}`, 200, `"monto":350`},

		// pedidos y pagos (socio activo: 10 % de descuento sobre $40)
		{"método de pago inválido", "POST", u + "/pedidos", `{"metodo_pago":"cheque"}`, 400, "método de pago"},
		{"confirmar pedido", "POST", u + "/pedidos", `{"metodo_pago":"transferencia"}`, 201, `"total":36`},
		{"carrito vaciado", "GET", u + "/carrito", "", 200, `"items":[]`},
		{"historial", "GET", u + "/pedidos", "", 200, "PED-0001"},
		{"consultar pedido", "GET", "/api/pedidos/PED-0001", "", 200, `"descuento":4`},
		{"pedido inexistente", "GET", "/api/pedidos/PED-9999", "", 404, "no encontrado"},
		{"stock descontado", "GET", "/api/articulos/R001", "", 200, `"stock":38`},
		{"métodos de pago", "GET", "/api/pagos/metodos", "", 200, "transferencia"},
		{"pagos del usuario", "GET", u + "/pagos", "", 200, "PAG-0003"},
		{"cancelar pedido", "DELETE", "/api/pedidos/PED-0001", "", 200, `"estado":"cancelado"`},
		{"pago reembolsado", "GET", "/api/pagos/PAG-0003", "", 200, `"reembolsado":true`},
		{"stock repuesto", "GET", "/api/articulos/R001", "", 200, `"stock":40`},
		{"cancelar dos veces", "DELETE", "/api/pedidos/PED-0001", "", 409, "aún no se envían"},
		{"agregar para segundo pedido", "POST", u + "/carrito", `{"codigo":"A001","cantidad":1}`, 200, "A001"},
		{"segundo pedido", "POST", u + "/pedidos", `{"metodo_pago":"efectivo"}`, 201, "PED-0002"},
		{"marcar enviado", "PUT", "/api/pedidos/PED-0002/estado", `{"estado":"enviado"}`, 200, `"estado":"enviado"`},
		{"retroceder estado", "PUT", "/api/pedidos/PED-0002/estado", `{"estado":"pagado"}`, 409, "no puede pasar"},
		{"estado inexistente", "PUT", "/api/pedidos/PED-0002/estado", `{"estado":"perdido"}`, 400, "estado no válido"},
		{"cancelar enviado", "DELETE", "/api/pedidos/PED-0002", "", 409, "aún no se envían"},
		{"pago inexistente", "GET", "/api/pagos/PAG-9999", "", 404, "no encontrado"},

		// fin de suscripción
		{"cancelar suscripción", "DELETE", u + "/suscripcion", "", 200, "cancelada"},
		{"renovar cancelada", "POST", u + "/suscripcion/renovar", `{"metodo_pago":"tarjeta"}`, 409, "cancelada"},

		// soporte
		{"crear ticket", "POST", u + "/tickets", `{"tipo":"sugerencia","mensaje":"Agregar más sabores de proteína"}`, 201, "TCK-0001"},
		{"mensaje corto", "POST", u + "/tickets", `{"tipo":"queja","mensaje":"mal"}`, 400, "10 caracteres"},
		{"tipo inválido", "POST", u + "/tickets", `{"tipo":"felicitación","mensaje":"Excelente servicio siempre"}`, 400, "tipo no válido"},
		{"tickets del usuario", "GET", u + "/tickets", "", 200, "TCK-0001"},
		{"tickets abiertos", "GET", "/api/tickets?estado=abierto", "", 200, "TCK-0001"},
		{"estado de ticket inválido", "GET", "/api/tickets?estado=perdido", "", 400, "estado no válido"},
		{"consultar ticket", "GET", "/api/tickets/TCK-0001", "", 200, "sabores"},
		{"responder ticket", "PUT", "/api/tickets/TCK-0001/respuesta", `{"respuesta":"Llegan nuevos sabores en enero"}`, 200, `"estado":"respondido"`},
		{"cerrar ticket", "PUT", "/api/tickets/TCK-0001/cerrar", "", 200, `"estado":"cerrado"`},
		{"responder cerrado", "PUT", "/api/tickets/TCK-0001/respuesta", `{"respuesta":"Otra"}`, 409, "cerrado"},
		{"ticket inexistente", "GET", "/api/tickets/TCK-9999", "", 404, "no encontrado"},

		// otros
		{"ruta inexistente", "GET", "/api/nada", "", 404, "no existe"},
		{"interfaz web", "GET", "/", "", 200, "FitMarket"},
	}

	for _, p := range pasos {
		var cuerpo io.Reader
		if p.cuerpo != "" {
			cuerpo = strings.NewReader(p.cuerpo)
		}
		req, err := http.NewRequest(p.metodo, ts.URL+p.ruta, cuerpo)
		if err != nil {
			t.Fatalf("%s: %v", p.nombre, err)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("%s: %v", p.nombre, err)
		}
		datos, err := io.ReadAll(resp.Body)
		if cerrar := resp.Body.Close(); cerrar != nil {
			t.Errorf("%s: no se pudo cerrar la respuesta: %v", p.nombre, cerrar)
		}
		if err != nil {
			t.Fatalf("%s: %v", p.nombre, err)
		}
		if resp.StatusCode != p.codigo {
			t.Errorf("%s: código %d, se esperaba %d (%s)", p.nombre, resp.StatusCode, p.codigo, datos)
		}
		if !strings.Contains(string(datos), p.contiene) {
			t.Errorf("%s: la respuesta no contiene %q: %s", p.nombre, p.contiene, datos)
		}
	}
}
