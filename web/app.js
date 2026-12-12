// =====================================================================
// FitMarket — lógica del sitio web
// =====================================================================
// El navegador no guarda datos del negocio: todo se pide al servidor Go
// mediante fetch() a los servicios REST /api/... y las respuestas llegan
// en JSON. Este archivo solo dibuja la información y envía formularios.

"use strict";

// ---------------------------------------------------------------------
// Estado de la página
// ---------------------------------------------------------------------
const estado = {
  usuario: leerSesion(),   // {cedula, nombre, correo} o null
  claveAdmin: "",          // se pide en la pestaña Administración
};

// La sesión se recuerda mientras la pestaña esté abierta.
function leerSesion() {
  try { return JSON.parse(sessionStorage.getItem("fitmarket.usuario")); } catch { return null; }
}
function guardarSesion(u) {
  estado.usuario = u;
  try { u ? sessionStorage.setItem("fitmarket.usuario", JSON.stringify(u)) : sessionStorage.removeItem("fitmarket.usuario"); } catch { /* sin almacenamiento: solo en memoria */ }
}

// ---------------------------------------------------------------------
// Utilidades
// ---------------------------------------------------------------------
const $ = (id) => document.getElementById(id);
const dinero = (n) => "$" + Number(n).toFixed(2);

// esc evita que un texto escrito por un usuario se interprete como HTML.
function esc(texto) {
  return String(texto ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
}

// avisar muestra un mensaje temporal en la esquina.
function avisar(mensaje, tipo = "exito") {
  const div = document.createElement("div");
  div.className = "aviso " + tipo;
  div.textContent = mensaje;
  $("avisos").appendChild(div);
  setTimeout(() => div.remove(), 4200);
}

// api hace una petición al servidor. Serializa el cuerpo con JSON.stringify
// y deserializa la respuesta con res.json(). Si el código HTTP no es 2xx,
// lanza un Error con el mensaje {"error": "..."} que envía el servidor.
async function api(metodo, ruta, cuerpo, admin = false) {
  const opciones = { method: metodo, headers: {} };
  if (cuerpo !== undefined) {
    opciones.headers["Content-Type"] = "application/json";
    opciones.body = JSON.stringify(cuerpo);
  }
  if (admin) opciones.headers["X-Clave-Admin"] = estado.claveAdmin;
  const res = await fetch(ruta, opciones);
  const datos = await res.json();
  if (!res.ok) {
    const error = new Error(datos.error || "Error " + res.status);
    error.status = res.status;
    throw error;
  }
  return datos;
}

// intentar ejecuta una acción y muestra el error si ocurre.
async function intentar(accion) {
  try { await accion(); } catch (e) { avisar(e.message, "error"); }
}

const rutaUsuario = (resto = "") => `/api/usuarios/${estado.usuario.cedula}${resto}`;

// ---------------------------------------------------------------------
// Navegación entre vistas
// ---------------------------------------------------------------------
const cargadores = {
  tienda: cargarTienda, carrito: cargarCarrito, pedidos: cargarPedidos, membresia: cargarMembresia,
  soporte: cargarTickets, cuenta: cargarCuenta, admin: cargarAdmin, concurrencia: cargarConcurrencia,
};

function mostrarVista(nombre) {
  document.querySelectorAll(".vista").forEach((v) => v.classList.toggle("visible", v.id === "vista-" + nombre));
  document.querySelectorAll("#menu button").forEach((b) => b.classList.toggle("activa", b.dataset.vista === nombre));
  intentar(cargadores[nombre]);
}

document.querySelectorAll("#menu button").forEach((b) => b.addEventListener("click", () => {
  const necesitaSesion = b.classList.contains("requiereSesion") || b.dataset.vista === "carrito";
  if (necesitaSesion && !estado.usuario) { abrirDialogo(); return; }
  mostrarVista(b.dataset.vista);
}));

// ---------------------------------------------------------------------
// Sesión: iniciar, registrarse, salir
// ---------------------------------------------------------------------
function pintarSesion() {
  const zona = $("zonaSesion");
  if (estado.usuario) {
    zona.innerHTML = `<span>Hola, <b>${esc(estado.usuario.nombre)}</b></span><button class="secundario" id="btnSalir">Salir</button>`;
    $("btnSalir").onclick = () => { guardarSesion(null); pintarSesion(); mostrarVista("tienda"); };
    actualizarContador();
  } else {
    zona.innerHTML = `<button class="lima" id="btnEntrar">Ingresar</button>`;
    $("btnEntrar").onclick = abrirDialogo;
    $("contadorCarrito").textContent = "0";
  }
}

function abrirDialogo() { $("dialogoSesion").showModal(); }
$("cerrarDialogo").onclick = () => $("dialogoSesion").close();

function cambiarPestana(registro) {
  $("formLogin").classList.toggle("oculto", registro);
  $("formRegistro").classList.toggle("oculto", !registro);
  $("tabLogin").classList.toggle("activa", !registro);
  $("tabRegistro").classList.toggle("activa", registro);
}
$("tabLogin").onclick = (e) => { e.preventDefault(); cambiarPestana(false); };
$("tabRegistro").onclick = (e) => { e.preventDefault(); cambiarPestana(true); };

$("formLogin").onsubmit = (e) => {
  e.preventDefault();
  intentar(async () => {
    const u = await api("POST", "/api/login", { correo: $("loginCorreo").value, clave: $("loginClave").value });
    guardarSesion(u);
    $("dialogoSesion").close();
    pintarSesion();
    avisar("Bienvenido(a), " + u.nombre);
  });
};

$("formRegistro").onsubmit = (e) => {
  e.preventDefault();
  intentar(async () => {
    const u = await api("POST", "/api/usuarios", {
      cedula: $("regCedula").value, nombre: $("regNombre").value, correo: $("regCorreo").value, clave: $("regClave").value,
    });
    guardarSesion(u);
    $("dialogoSesion").close();
    pintarSesion();
    avisar("Cuenta creada. ¡Bienvenido(a), " + u.nombre + "!");
  });
};

// ---------------------------------------------------------------------
// Tienda
// ---------------------------------------------------------------------
async function cargarTienda() {
  const params = new URLSearchParams();
  if ($("filtroCategoria").value) params.set("categoria", $("filtroCategoria").value);
  if ($("filtroPrecio").value) params.set("precio_max", $("filtroPrecio").value);
  // Las dos listas se piden en paralelo con Promise.all.
  const [articulos, suplementos] = await Promise.all([
    api("GET", "/api/articulos?" + params), api("GET", "/api/suplementos"),
  ]);
  $("listaArticulos").innerHTML = articulos.map((a) => tarjetaProducto(a, `<span class="etiqueta">${esc(a.categoria)}</span>`)).join("")
    || `<p class="nota">No hay artículos con ese filtro.</p>`;
  $("listaSuplementos").innerHTML = suplementos.map((s) => tarjetaProducto(s,
    `<span class="etiqueta">${esc(s.tipo)}</span><span class="etiqueta">${esc(s.sabor)}</span>` +
    (s.vencido ? `<span class="etiqueta mal">vencido ${esc(s.vence)}</span>` : `<span class="etiqueta">vence ${esc(s.vence)}</span>`),
    s.vencido)).join("");
}

function tarjetaProducto(p, etiquetas, bloqueado = false) {
  const agotado = p.stock === 0;
  return `<div class="producto">
    <span class="codigo">${esc(p.codigo)}</span>
    <span class="nombre">${esc(p.nombre)}</span>
    <div>${etiquetas}</div>
    <span class="precio">${dinero(p.precio)}</span>
    <span class="nota">${agotado ? '<span class="etiqueta mal">agotado</span>' : p.stock + " disponibles"}</span>
    <div class="pie">
      <input type="number" min="1" value="1" id="cant-${esc(p.codigo)}">
      <button onclick="agregar('${esc(p.codigo)}')" ${agotado || bloqueado ? "disabled" : ""}>Agregar</button>
    </div>
  </div>`;
}

$("btnFiltrar").onclick = () => intentar(cargarTienda);

// agregar envía el producto al carrito del cliente (POST .../carrito).
function agregar(codigo) {
  if (!estado.usuario) { abrirDialogo(); return; }
  intentar(async () => {
    const cantidad = parseInt($("cant-" + codigo).value, 10);
    const c = await api("POST", rutaUsuario("/carrito"), { codigo, cantidad });
    $("contadorCarrito").textContent = c.items.reduce((t, i) => t + i.cantidad, 0);
    avisar(`Agregado al carrito (${cantidad} × ${codigo})`);
  });
}

async function actualizarContador() {
  if (!estado.usuario) return;
  try {
    const c = await api("GET", rutaUsuario("/carrito"));
    $("contadorCarrito").textContent = c.items.reduce((t, i) => t + i.cantidad, 0);
  } catch { /* si el usuario ya no existe (servidor reiniciado) se cierra la sesión */ guardarSesion(null); pintarSesion(); }
}

// ---------------------------------------------------------------------
// Carrito y pago
// ---------------------------------------------------------------------

// camposPago dibuja el selector de método de pago y sus datos.
function camposPago(contenedor, prefijo) {
  contenedor.innerHTML = `
    <label>Método de pago
      <select id="${prefijo}-tipo">
        <option value="tarjeta">Tarjeta (límite $500)</option>
        <option value="transferencia">Transferencia</option>
        <option value="efectivo">Efectivo (límite $1000)</option>
      </select></label>
    <div id="${prefijo}-tarjeta">
      <label>Número de tarjeta <input id="${prefijo}-numero" maxlength="16" value="4111111111111111"></label>
      <label>Titular <input id="${prefijo}-titular" value="${esc(estado.usuario?.nombre)}"></label>
    </div>
    <div id="${prefijo}-transferencia" class="oculto">
      <label>Banco <input id="${prefijo}-banco" value="Pichincha"></label>
      <label>Referencia <input id="${prefijo}-referencia" placeholder="mínimo 4 caracteres"></label>
    </div>`;
  const tipo = $(prefijo + "-tipo");
  tipo.onchange = () => {
    $(prefijo + "-tarjeta").classList.toggle("oculto", tipo.value !== "tarjeta");
    $(prefijo + "-transferencia").classList.toggle("oculto", tipo.value !== "transferencia");
  };
}

// leerPago arma el objeto JSON del método de pago que espera el servidor.
function leerPago(prefijo) {
  const tipo = $(prefijo + "-tipo").value;
  if (tipo === "tarjeta") return { tipo, numero: $(prefijo + "-numero").value, titular: $(prefijo + "-titular").value };
  if (tipo === "transferencia") return { tipo, banco: $(prefijo + "-banco").value, referencia: $(prefijo + "-referencia").value };
  return { tipo };
}

async function cargarCarrito() {
  const [c, socio] = await Promise.all([api("GET", rutaUsuario("/carrito")), esSocio()]);
  $("contadorCarrito").textContent = c.items.reduce((t, i) => t + i.cantidad, 0);
  if (c.items.length === 0) {
    $("contenidoCarrito").innerHTML = `<p class="nota">El carrito está vacío.</p>`;
    $("formPago").classList.add("oculto");
    return;
  }
  $("contenidoCarrito").innerHTML = `<table>
    <thead><tr><th>Producto</th><th>Detalle</th><th class="num">Precio</th><th class="num">Cant.</th><th class="num">Subtotal</th><th></th></tr></thead>
    <tbody>${c.items.map((i) => `<tr><td>${esc(i.codigo)} · ${esc(i.nombre)}</td><td class="nota">${esc(i.detalle)}</td>
      <td class="num">${dinero(i.precio)}</td><td class="num">${i.cantidad}</td><td class="num">${dinero(i.subtotal)}</td>
      <td><button class="secundario" onclick="quitar('${esc(i.codigo)}')">Quitar</button></td></tr>`).join("")}</tbody>
    <tfoot><tr><td colspan="4">Total</td><td class="num">${dinero(c.total)}</td><td></td></tr></tfoot></table>`;
  $("avisoSocio").textContent = socio
    ? `Eres socio activo: se aplicará 10 % de descuento (total a pagar ${dinero(c.total * 0.9)}).`
    : "Los socios con membresía activa reciben 10 % de descuento.";
  camposPago($("camposPago"), "pago");
  $("formPago").classList.remove("oculto");
}

async function esSocio() {
  try { return (await api("GET", rutaUsuario("/suscripcion"))).estado === "activa"; } catch { return false; }
}

function quitar(codigo) {
  intentar(async () => { await api("DELETE", rutaUsuario("/carrito/" + codigo)); await cargarCarrito(); });
}

$("formPago").onsubmit = (e) => {
  e.preventDefault();
  intentar(async () => {
    const p = await api("POST", rutaUsuario("/pedidos"), { metodo_pago: leerPago("pago") });
    avisar(`Pedido ${p.id} confirmado. Total pagado ${dinero(p.total)}`);
    $("contadorCarrito").textContent = "0";
    mostrarVista("pedidos");
  });
};

// ---------------------------------------------------------------------
// Pedidos
// ---------------------------------------------------------------------
const claseEstado = { pagado: "alerta", enviado: "", entregado: "bien", cancelado: "mal" };

function tablaPedidos(lista, acciones) {
  if (lista.length === 0) return `<p class="nota">No hay pedidos.</p>`;
  return `<table><thead><tr><th>Pedido</th><th>Fecha</th><th>Productos</th><th class="num">Descuento</th>
    <th class="num">Total</th><th>Pago</th><th>Estado</th><th></th></tr></thead><tbody>
    ${lista.map((p) => `<tr><td><b>${esc(p.id)}</b><br><span class="nota">${esc(p.cedula)}</span></td><td>${esc(p.fecha)}</td>
      <td>${p.lineas.map((l) => `${l.cantidad} × ${esc(l.nombre)}`).join("<br>")}</td>
      <td class="num">${p.descuento ? "-" + dinero(p.descuento) : "—"}</td><td class="num">${dinero(p.total)}</td>
      <td class="nota">${esc(p.pago.metodo)}<br>${esc(p.pago.id)}</td>
      <td><span class="etiqueta ${claseEstado[p.estado] ?? ""}">${esc(p.estado)}</span></td>
      <td>${acciones(p)}</td></tr>`).join("")}</tbody></table>`;
}

async function cargarPedidos() {
  const lista = await api("GET", rutaUsuario("/pedidos"));
  $("listaPedidos").innerHTML = tablaPedidos(lista, (p) =>
    p.estado === "pagado" ? `<button class="peligro" onclick="cancelarPedido('${esc(p.id)}')">Cancelar</button>` : "");
}

function cancelarPedido(id) {
  if (!confirm("¿Cancelar el pedido " + id + "? Se reembolsará el pago.")) return;
  intentar(async () => { await api("DELETE", rutaUsuario("/pedidos/" + id)); avisar("Pedido cancelado y reembolsado"); await cargarPedidos(); });
}

// ---------------------------------------------------------------------
// Membresía
// ---------------------------------------------------------------------
let suscripcionActual = null;

async function cargarMembresia() {
  const planes = await api("GET", "/api/planes");
  $("planMembresia").innerHTML = planes.map((p) =>
    `<option value="${esc(p.nombre)}">${esc(p.nombre)} — ${dinero(p.precio)} (${p.duracion_meses} mes${p.duracion_meses > 1 ? "es" : ""})</option>`).join("");
  try { suscripcionActual = await api("GET", rutaUsuario("/suscripcion")); } catch { suscripcionActual = null; }

  const s = suscripcionActual;
  if (!s) {
    $("estadoMembresia").innerHTML = `<p>No tienes membresía. Suscríbete y obtén 10 % de descuento en la tienda.</p>`;
  } else {
    $("estadoMembresia").innerHTML = `<p>Plan <b>${esc(s.plan.nombre)}</b> · estado
      <span class="etiqueta ${s.estado === "activa" ? "bien" : "mal"}">${esc(s.estado)}</span></p>
      <p class="nota">Desde ${esc(s.inicio)} hasta ${esc(s.vence)} · ${s.dias_restantes} días restantes</p>
      <div class="en-linea">
        <button class="secundario" onclick="cambiarPlan()">Cambiar a ${s.plan.nombre === "mensual" ? "anual" : "mensual"}</button>
        ${s.estado !== "cancelada" ? `<button class="peligro" onclick="cancelarMembresia()">Cancelar membresía</button>` : ""}
      </div>`;
  }
  // Sin membresía o cancelada: suscribir. Con membresía vigente o vencida: renovar.
  const renovar = s && s.estado !== "cancelada";
  $("tituloMembresia").textContent = renovar ? "Renovar membresía" : "Suscribirme";
  $("planMembresia").parentElement.classList.toggle("oculto", renovar);
  camposPago($("camposPagoMembresia"), "memb");
}

$("formMembresia").onsubmit = (e) => {
  e.preventDefault();
  intentar(async () => {
    const metodo_pago = leerPago("memb");
    const renovar = suscripcionActual && suscripcionActual.estado !== "cancelada";
    const r = renovar
      ? await api("POST", rutaUsuario("/suscripcion/renovar"), { metodo_pago })
      : await api("POST", rutaUsuario("/suscripcion"), { plan: $("planMembresia").value, metodo_pago });
    avisar(`Pago ${r.pago.id} por ${dinero(r.pago.monto)} registrado. Vence: ${r.suscripcion.vence}`);
    await cargarMembresia();
  });
};

function cambiarPlan() {
  const nuevo = suscripcionActual.plan.nombre === "mensual" ? "anual" : "mensual";
  intentar(async () => { await api("PUT", rutaUsuario("/suscripcion/plan"), { plan: nuevo }); avisar("Plan cambiado a " + nuevo); await cargarMembresia(); });
}

function cancelarMembresia() {
  if (!confirm("¿Cancelar la membresía?")) return;
  intentar(async () => { await api("DELETE", rutaUsuario("/suscripcion")); avisar("Membresía cancelada"); await cargarMembresia(); });
}

// ---------------------------------------------------------------------
// Soporte
// ---------------------------------------------------------------------
function tablaTickets(lista, acciones = () => "") {
  if (lista.length === 0) return `<p class="nota">No hay tickets.</p>`;
  return `<table><thead><tr><th>Ticket</th><th>Tipo</th><th>Mensaje</th><th>Respuesta</th><th>Estado</th><th></th></tr></thead><tbody>
    ${lista.map((t) => `<tr><td><b>${esc(t.id)}</b><br><span class="nota">${esc(t.fecha)}</span></td><td>${esc(t.tipo)}</td>
      <td>${esc(t.mensaje)}</td><td>${esc(t.respuesta) || '<span class="nota">—</span>'}</td>
      <td><span class="etiqueta ${t.estado === "cerrado" ? "" : t.estado === "respondido" ? "bien" : "alerta"}">${esc(t.estado)}</span></td>
      <td>${acciones(t)}</td></tr>`).join("")}</tbody></table>`;
}

async function cargarTickets() {
  $("listaTickets").innerHTML = tablaTickets(await api("GET", rutaUsuario("/tickets")));
}

$("formTicket").onsubmit = (e) => {
  e.preventDefault();
  intentar(async () => {
    const t = await api("POST", rutaUsuario("/tickets"), { tipo: $("tipoTicket").value, mensaje: $("mensajeTicket").value });
    $("mensajeTicket").value = "";
    avisar("Ticket " + t.id + " enviado");
    await cargarTickets();
  });
};

// ---------------------------------------------------------------------
// Mi cuenta
// ---------------------------------------------------------------------
async function cargarCuenta() {
  const [u, pagos] = await Promise.all([api("GET", rutaUsuario()), api("GET", rutaUsuario("/pagos"))]);
  $("datosCuenta").innerHTML = `<p><b>${esc(u.nombre)}</b></p><p class="nota">Cédula ${esc(u.cedula)} · ${esc(u.correo)}</p>`;
  $("listaPagos").innerHTML = pagos.length === 0 ? `<p class="nota">Aún no hay pagos.</p>` :
    `<table><thead><tr><th>Pago</th><th>Fecha</th><th>Concepto</th><th>Método</th><th class="num">Monto</th><th>Estado</th></tr></thead><tbody>
    ${pagos.map((p) => `<tr><td>${esc(p.id)}</td><td>${esc(p.fecha)}</td><td>${esc(p.concepto)}</td><td>${esc(p.metodo)}</td>
      <td class="num">${dinero(p.monto)}</td><td>${p.reembolsado ? '<span class="etiqueta mal">reembolsado</span>' : '<span class="etiqueta bien">cobrado</span>'}</td></tr>`).join("")}
    </tbody></table>`;
}

$("formCorreo").onsubmit = (e) => {
  e.preventDefault();
  intentar(async () => {
    const u = await api("PUT", rutaUsuario("/correo"), { correo: $("nuevoCorreo").value });
    guardarSesion(u);
    avisar("Correo actualizado");
    await cargarCuenta();
  });
};

// ---------------------------------------------------------------------
// Administración
// ---------------------------------------------------------------------
async function cargarAdmin() {
  if (!estado.claveAdmin) return;
  const [pedidos, tickets, porVencer] = await Promise.all([
    api("GET", "/api/admin/pedidos", undefined, true),
    api("GET", "/api/admin/tickets", undefined, true),
    api("GET", "/api/admin/suplementos/por-vencer?dias=60", undefined, true),
  ]);
  const siguiente = { pagado: "enviado", enviado: "entregado" };
  $("adminPedidos").innerHTML = tablaPedidos(pedidos, (p) => siguiente[p.estado]
    ? `<button class="secundario" onclick="cambiarEstado('${esc(p.id)}','${siguiente[p.estado]}')">Marcar ${siguiente[p.estado]}</button>` : "");
  $("adminTickets").innerHTML = tablaTickets(tickets, (t) => t.estado === "cerrado" ? "" :
    `<button class="secundario" onclick="responderTicket('${esc(t.id)}')">Responder</button>
     <button class="enlace" onclick="cerrarTicket('${esc(t.id)}')">Cerrar</button>`);
  $("adminPorVencer").innerHTML = porVencer.length === 0 ? `<p class="nota">Ninguno vence en los próximos 60 días.</p>` :
    porVencer.map((s) => `<span class="etiqueta alerta">${esc(s.codigo)} ${esc(s.nombre)} · ${esc(s.vence)}</span>`).join(" ");
}

$("formClaveAdmin").onsubmit = (e) => {
  e.preventDefault();
  estado.claveAdmin = $("claveAdmin").value;
  intentar(async () => {
    try {
      await cargarAdmin();
      $("panelAdmin").classList.remove("oculto");
      $("formClaveAdmin").classList.add("oculto");
    } catch (err) { estado.claveAdmin = ""; throw err; }
  });
};

$("btnReporte").onclick = () => intentar(async () => {
  const r = await api("GET", "/api/admin/reporte", undefined, true);
  $("reporte").innerHTML = `<div class="cifra"><div class="valor">${r.goroutines_usadas}</div>
      <div class="rotulo">goroutines · ${esc(r.tiempo_total)} · ${r.completo ? "completo" : "parcial"}</div></div>` +
    r.secciones.map((s) => `<div class="cifra"><b>${esc(s.nombre)}</b> <span class="nota">(${esc(s.tiempo)})</span>
      ${formatearDatos(s.datos)}</div>`).join("");
});

// formatearDatos convierte los datos de una sección del reporte en una lista legible.
function formatearDatos(datos) {
  const valor = (v, k) => /total|valor/.test(k) ? dinero(v) : Array.isArray(v) ? (v.length ? v.map(esc).join("<br>") : "—")
    : typeof v === "object" ? Object.entries(v).map(([k, n]) => `${esc(k)}: ${esc(n)}`).join(" · ")
    : esc(v);
  return `<table class="mini">${Object.entries(datos).map(([k, v]) =>
    `<tr><td>${esc(k.replaceAll("_", " "))}</td><td class="num">${valor(v, k)}</td></tr>`).join("")}</table>`;
}

function cambiarEstado(id, nuevo) {
  intentar(async () => { await api("PUT", `/api/admin/pedidos/${id}/estado`, { estado: nuevo }, true); avisar(`${id} → ${nuevo}`); await cargarAdmin(); });
}
function responderTicket(id) {
  const respuesta = prompt("Respuesta para " + id);
  if (respuesta === null) return;
  intentar(async () => { await api("PUT", `/api/admin/tickets/${id}/respuesta`, { respuesta }, true); avisar("Ticket respondido"); await cargarAdmin(); });
}
function cerrarTicket(id) {
  intentar(async () => { await api("PUT", `/api/admin/tickets/${id}/cerrar`, undefined, true); avisar("Ticket cerrado"); await cargarAdmin(); });
}

$("formArticulo").onsubmit = (e) => {
  e.preventDefault();
  intentar(async () => {
    const a = await api("POST", "/api/admin/articulos", {
      codigo: $("artCodigo").value, nombre: $("artNombre").value, categoria: $("artCategoria").value,
      precio: parseFloat($("artPrecio").value), stock: parseInt($("artStock").value, 10),
    }, true);
    avisar("Artículo " + a.codigo + " agregado");
    e.target.reset();
  });
};

// ---------------------------------------------------------------------
// Concurrencia: compras simultáneas desde el navegador
// ---------------------------------------------------------------------
let temporizadorEstadisticas = null;

async function cargarConcurrencia() {
  const articulos = await api("GET", "/api/articulos");
  const elegido = $("simProducto").value || "A001";
  $("simProducto").innerHTML = articulos.map((a) =>
    `<option value="${esc(a.codigo)}" ${a.codigo === elegido ? "selected" : ""}>${esc(a.codigo)} · ${esc(a.nombre)} (${a.stock} u.)</option>`).join("");
  await pintarEstadisticas();
  // Las estadísticas se refrescan cada segundo mientras la vista está abierta.
  clearInterval(temporizadorEstadisticas);
  temporizadorEstadisticas = setInterval(() => {
    if (!$("vista-concurrencia").classList.contains("visible")) { clearInterval(temporizadorEstadisticas); return; }
    pintarEstadisticas().catch(() => clearInterval(temporizadorEstadisticas));
  }, 1000);
}

async function pintarEstadisticas() {
  const e = await api("GET", "/api/estadisticas");
  const cifras = [
    [e.peticiones_totales, "peticiones atendidas"], [e.maximo_simultaneas, "máximo simultáneas"],
    [e.goroutines_activas, "goroutines activas"], [e.nucleos_cpu, "núcleos de CPU"],
  ];
  $("estadisticas").innerHTML = cifras.map(([v, r]) => `<div class="cifra"><div class="valor">${v}</div><div class="rotulo">${r}</div></div>`).join("");
}

$("formSimulacion").onsubmit = (e) => {
  e.preventDefault();
  intentar(async () => {
    const codigo = $("simProducto").value;
    const n = Math.min(100, Math.max(2, parseInt($("simClientes").value, 10) || 20));
    const inicial = await api("GET", "/api/articulos/" + codigo);
    $("resultadoSimulacion").innerHTML = `<p class="nota">Preparando ${n} compradores…</p>`;

    // 1. Cada comprador se registra y deja 1 unidad en su carrito.
    const semilla = Date.now() % 1000000;
    const compradores = [];
    for (let i = 0; i < n; i++) {
      const cedula = "08" + String(i % 100).padStart(2, "0") + String((semilla + i) % 1000000).padStart(6, "0");
      await api("POST", "/api/usuarios", { cedula, nombre: "Comprador " + (i + 1), correo: `web${i + 1}.${cedula}@prueba.com`, clave: "clave123" });
      await api("POST", `/api/usuarios/${cedula}/carrito`, { codigo, cantidad: 1 });
      compradores.push(cedula);
    }

    // 2. Todas las confirmaciones salen A LA VEZ: Promise.allSettled espera a
    //    que terminen todas, hayan salido bien o mal.
    const t0 = performance.now();
    const resultados = await Promise.allSettled(compradores.map((cedula) =>
      api("POST", `/api/usuarios/${cedula}/pedidos`, { metodo_pago: { tipo: "efectivo" } })));
    const ms = Math.round(performance.now() - t0);

    const final = await api("GET", "/api/articulos/" + codigo);
    const exitos = resultados.filter((r) => r.status === "fulfilled").length;
    $("resultadoSimulacion").innerHTML = `
      <div class="rejilla">
        <div class="cifra"><div class="valor">${inicial.stock}</div><div class="rotulo">stock inicial</div></div>
        <div class="cifra"><div class="valor" style="color:var(--verde)">${exitos}</div><div class="rotulo">compras exitosas (201)</div></div>
        <div class="cifra"><div class="valor" style="color:var(--rojo)">${n - exitos}</div><div class="rotulo">rechazadas (409 sin stock)</div></div>
        <div class="cifra"><div class="valor">${final.stock}</div><div class="rotulo">stock final · ${ms} ms</div></div>
      </div>
      <div class="compradores">${resultados.map((r, i) => r.status === "fulfilled"
        ? `<div class="comprador ok">#${i + 1} ✓ ${esc(r.value.id)}</div>`
        : `<div class="comprador no" title="${esc(r.reason.message)}">#${i + 1} ✗ ${r.reason.status ?? ""}</div>`).join("")}</div>
      <p class="nota">${exitos === Math.min(inicial.stock, n) && final.stock >= 0
        ? "Resultado coherente: se vendieron exactamente las unidades que había."
        : "Atención: el resultado no coincide con el stock inicial."}</p>`;
    await cargarConcurrencia();
  });
};

$("btnReponer").onclick = () => intentar(async () => {
  const clave = estado.claveAdmin || prompt("Clave de administración");
  if (!clave) return;
  estado.claveAdmin = clave;
  const a = await api("POST", `/api/admin/articulos/${$("simProducto").value}/reponer`, { cantidad: 5 }, true);
  avisar(`${a.codigo} ahora tiene ${a.stock} unidades`);
  await cargarConcurrencia();
});

// ---------------------------------------------------------------------
// Inicio
// ---------------------------------------------------------------------
pintarSesion();
mostrarVista("tienda");

