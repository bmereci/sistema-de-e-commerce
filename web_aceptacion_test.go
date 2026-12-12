package main

// =====================================================================
// PRUEBAS DE ACEPTACIÓN
// =====================================================================
// Cada prueba es una HISTORIA DE USUARIO escrita como
//   DADO   (situación inicial)
//   CUANDO (acción del usuario)
//   ENTONCES (resultado que el usuario espera)
// y se ejecuta contra el sistema completo por HTTP, tal como lo usaría
// el sitio web. Si todas pasan, el sistema cumple los requisitos.
// Ejecutar: go test -run Aceptacion -v

import (
	"testing"
)

// HU-01: Como visitante quiero registrarme para poder comprar.
func TestAceptacionHU01Registro(t *testing.T) {
	api := nuevoServidorDePrueba(t)
	// DADO un visitante sin cuenta
	nuevo := solicitudRegistro{Cedula: "1012345678", Nombre: "Angel Mereci", Correo: "angel@correo.com", Clave: "segura1"}
	// CUANDO se registra con datos válidos
	var u usuarioJSON
	pedir(t, api, "POST", "/api/usuarios", nuevo, &u, 201)
	// ENTONCES puede iniciar sesión con su correo y clave
	pedir(t, api, "POST", "/api/login", map[string]string{"correo": "angel@correo.com", "clave": "segura1"}, &u, 200)
	if u.Nombre != "Angel Mereci" {
		t.Errorf("sesión de %q", u.Nombre)
	}
	// Y la respuesta nunca incluye la clave
	var crudo map[string]any
	pedir(t, api, "GET", "/api/usuarios/1012345678", nil, &crudo, 200)
	if _, expuesta := crudo["clave"]; expuesta {
		t.Error("la clave no debe enviarse en el JSON")
	}
}

// HU-02: Como cliente quiero filtrar artículos por categoría y precio.
func TestAceptacionHU02FiltrarCatalogo(t *testing.T) {
	api := nuevoServidorDePrueba(t)
	// DADO el catálogo de demostración
	// CUANDO filtro accesorios de hasta $15
	var lista []articuloJSON
	pedir(t, api, "GET", "/api/articulos?categoria=accesorios&precio_max=15", nil, &lista, 200)
	// ENTONCES veo solo guantes ($12) y tomatodo ($9.90)
	if len(lista) != 2 {
		t.Fatalf("se esperaban 2 artículos, llegaron %d: %+v", len(lista), lista)
	}
	for _, a := range lista {
		if a.Categoria != "accesorios" || a.Precio > 15 {
			t.Errorf("artículo fuera del filtro: %+v", a)
		}
	}
}

// HU-03: Como cliente no quiero poder comprar un suplemento vencido.
func TestAceptacionHU03SuplementoVencido(t *testing.T) {
	api := nuevoServidorDePrueba(t)
	// DADO que S003 está vencido
	var s suplementoJSON
	pedir(t, api, "GET", "/api/suplementos/S003", nil, &s, 200)
	if !s.Vencido {
		t.Fatal("S003 debería figurar como vencido")
	}
	// CUANDO intento agregarlo al carrito
	var r respuestaError
	estado, err := api.Enviar("POST", "/api/usuarios/"+cedulaBryan+"/carrito", map[string]any{"codigo": "S003", "cantidad": 1}, &r)
	// ENTONCES el sistema lo rechaza con un mensaje claro
	if err != nil || estado != 409 || r.Error == "" {
		t.Errorf("HTTP %d %q %v", estado, r.Error, err)
	}
}

// HU-04: Como socio quiero 10 % de descuento en mis compras.
func TestAceptacionHU04DescuentoSocio(t *testing.T) {
	api := nuevoServidorDePrueba(t)
	base := "/api/usuarios/" + cedulaBryan
	efectivo := map[string]string{"tipo": "efectivo"}
	// DADO que me suscribo al plan mensual ($35)
	var op operacionConPagoJSON
	pedir(t, api, "POST", base+"/suscripcion", map[string]any{"plan": "mensual", "metodo_pago": efectivo}, &op, 201)
	if op.Pago.Monto != 35 || op.Suscripcion.Estado != "activa" {
		t.Fatalf("suscripción: %+v", op)
	}
	// CUANDO compro 2 sudaderas de $32
	pedir(t, api, "POST", base+"/carrito", map[string]any{"codigo": "R003", "cantidad": 2}, nil, 200)
	var p pedidoJSON
	pedir(t, api, "POST", base+"/pedidos", map[string]any{"metodo_pago": efectivo}, &p, 201)
	// ENTONCES pago $57.60 en lugar de $64
	if p.Subtotal != 64 || p.Descuento != 6.4 || p.Total != 57.6 {
		t.Errorf("subtotal=%.2f descuento=%.2f total=%.2f", p.Subtotal, p.Descuento, p.Total)
	}
}

// HU-05: Como cliente quiero que, si mi tarjeta es rechazada, pueda pagar de otra forma.
func TestAceptacionHU05CambiarMetodoDePago(t *testing.T) {
	api := nuevoServidorDePrueba(t)
	base := "/api/usuarios/" + cedulaBryan
	// DADO un carrito de $585
	pedir(t, api, "POST", base+"/carrito", map[string]any{"codigo": "C001", "cantidad": 9}, nil, 200)
	// CUANDO pago con tarjeta (límite $500)
	tarjeta := map[string]string{"tipo": "tarjeta", "numero": "4111111111111111", "titular": "Bryan Mereci"}
	pedir(t, api, "POST", base+"/pedidos", map[string]any{"metodo_pago": tarjeta}, nil, 402)
	// ENTONCES mi carrito sigue intacto y puedo pagar por transferencia
	var c carritoJSON
	pedir(t, api, "GET", base+"/carrito", nil, &c, 200)
	if c.Total != 585 {
		t.Fatalf("el carrito cambió tras el rechazo: %+v", c)
	}
	transferencia := map[string]string{"tipo": "transferencia", "banco": "Pichincha", "referencia": "778899"}
	pedir(t, api, "POST", base+"/pedidos", map[string]any{"metodo_pago": transferencia}, nil, 201)
}

// HU-06: Como administrador quiero hacer avanzar los pedidos hasta entregados.
func TestAceptacionHU06GestionDePedidos(t *testing.T) {
	api := nuevoServidorDePrueba(t)
	base := "/api/usuarios/" + cedulaBryan
	pedir(t, api, "POST", base+"/carrito", map[string]any{"codigo": "A002", "cantidad": 1}, nil, 200)
	var p pedidoJSON
	pedir(t, api, "POST", base+"/pedidos", map[string]any{"metodo_pago": map[string]string{"tipo": "efectivo"}}, &p, 201)

	// La clave de administración viaja en una cabecera; ClienteAPI no la envía,
	// así que se usa una petición armada a mano.
	cambiar := func(estado string, esperado int) {
		t.Helper()
		var r pedidoJSON
		codigo, err := enviarComoAdmin(api, "PUT", "/api/admin/pedidos/"+p.ID+"/estado", map[string]string{"estado": estado}, &r)
		if err != nil || codigo != esperado {
			t.Fatalf("→ %s: HTTP %d (se esperaba %d) %v", estado, codigo, esperado, err)
		}
	}
	// DADO un pedido pagado, CUANDO lo marco enviado y luego entregado
	cambiar("enviado", 200)
	cambiar("entregado", 200)
	// ENTONCES ya no puede volver atrás ni cancelarse
	cambiar("pagado", 409)
	pedir(t, api, "DELETE", base+"/pedidos/"+p.ID, nil, nil, 409)
}

// HU-07: Como cliente quiero enviar un ticket y ver la respuesta del gimnasio.
func TestAceptacionHU07Soporte(t *testing.T) {
	api := nuevoServidorDePrueba(t)
	base := "/api/usuarios/" + cedulaBryan
	var tk ticketJSON
	pedir(t, api, "POST", base+"/tickets", map[string]string{"tipo": "consulta", "mensaje": "¿Cuándo llega la creatina?"}, &tk, 201)
	codigo, err := enviarComoAdmin(api, "PUT", "/api/admin/tickets/"+tk.ID+"/respuesta", map[string]string{"respuesta": "El lunes"}, &tk)
	if err != nil || codigo != 200 {
		t.Fatalf("responder: HTTP %d %v", codigo, err)
	}
	var mios []ticketJSON
	pedir(t, api, "GET", base+"/tickets", nil, &mios, 200)
	if len(mios) != 1 || mios[0].Respuesta != "El lunes" || mios[0].Estado != "respondido" {
		t.Errorf("tickets del cliente: %+v", mios)
	}
}

// HU-08: Como administrador quiero un reporte del negocio en un solo paso.
func TestAceptacionHU08Reporte(t *testing.T) {
	api := nuevoServidorDePrueba(t)
	var r reporteJSON
	codigo, err := enviarComoAdmin(api, "GET", "/api/admin/reporte", nil, &r)
	if err != nil || codigo != 200 {
		t.Fatalf("HTTP %d %v", codigo, err)
	}
	if !r.Completo || len(r.Secciones) != 5 || r.Goroutines != 5 {
		t.Errorf("reporte incompleto: %+v", r)
	}
}
