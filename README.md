#                        # sistema-de-e-commerce


Sistema de gestión escrito en **Go** que permite a los clientes de un gimnasio
**registrarse**, **consultar ropa deportiva, accesorios y suplementos**,
**armar su carrito de compras**, **gestionar su membresía mensual o anual**, **pagar**, **dar seguimiento a los productos** y **comunicarse con atención al cliente**

## Introducción

El tema para este proyecto fue el desarrollo de un sistema de gestión de gimnasio mediante Programación Orientada a Objetos (POO), utilizando el lenguaje Go. La elección de este tema se fundamentó en la necesidad de aplicar los conocimientos de programación en un escenario práctico, donde varios usuarios pueden interactuar simultáneamente con diferentes funcionalidades y recursos del sistema. Además, permitió poner en práctica conceptos como encapsulamiento, modularidad, concurrencia y sincronización de datos, relacionándolos con principios importantes para el desarrollo de aplicaciones seguras y eficientes.

*aplicaciones en diferentes ámbitos*
La solución desarrollada no se limita únicamente a la administración de un gimnasio, sino que su arquitectura puede adaptarse a diferentes sectores donde varios usuarios necesitan acceder a recursos compartidos. Entre sus posibles aplicaciones se encuentran:
- Educación: sistemas de inscripción, gestión de estudiantes y asignación de recursos académicos.
- Salud: administración de citas médicas, turnos y disponibilidad de servicios.
- Comercio: gestión de inventarios, carritos de compras y procesamiento de pedidos.
- Empresas: control de recursos, administración de usuarios y gestión de procesos internos.
- Ciberseguridad: desarrollo de aplicaciones que requieren protección de datos, control de acceso e integridad de la información durante operaciones simultáneas.

*Visualización del futuro: FitMarket*

A futuro, el proyecto puede evolucionar hacia una aplicación más completa, incorporando una base de datos que permita almacenar información permanentemente, mecanismos de autenticación mediante tokens para mejorar el control de acceso y servicios desplegados en la nube para facilitar su disponibilidad desde diferentes ubicaciones.

Asimismo, se podrían implementar mecanismos adicionales de seguridad, auditoría de actividades y gestión de permisos, con el propósito de fortalecer la protección de la información. Estas mejoras permitirían transformar el programa inicial en una solución más escalable, confiable y adaptable a las necesidades de una organización.

## Objetivos

**Objetivo general**

Desarrollar un sistema de gestión de software en Go con enfoque de
programación orientada a objetos, organizado en módulos y paquetes con funciones
definidas, como base para su evolución hacia una aplicación web.

**Objetivos específicos del sistema**
1. Delimitar el alcance del sistema, identificando a sus usuarios y las
   funcionalidades que ofrecerá, y organizarlas en módulos con
   responsabilidades definidas.
   
2. Diseñar la estructura del proyecto en Go, con un paquete por módulo y
   dependencias en una sola dirección, declarando funciones con sus
   parámetros y retornos según los principios de la programación funcional.

3. Implementar las clases aplicando encapsulación, manejo de errores e interfaces. 

  **Objetivos específicos de la funcionalidad de la aplicación**

1.	Gestionar un catálogo de ropa deportiva, accesorios, suplementos con precios, manejando un stock .
   
2.	Permitir al cliente armar un carrito, pagar con distintos métodos y dar seguimiento al estado de su pedido.
  
3.	Administrar membresías mensuales y anuales: alta, consulta, renovación y cancelación.

4. Registrar y responder consultas, sugerencias, quejas y reclamos de los clientes.


  
  ## Alcance

**El sistema sí puede**

- Organizar sus funcionalidades en 8 módulos independientes, cada uno programado como un paquete de Go.
- Modelar cada elemento del negocio como una clase (struct) con atributos privados, constructor, getters y setters.
- Validar los datos en los setters y devolver un error claro cuando algo no es válido.
- Manejar los errores en todo el programa: cada error se informa o se resuelve con una acción alternativa.
- Usar interfaces para tratar de la misma forma objetos distintos (productos, métodos de pago, planes).
- Aplicar funciones de orden superior para filtrar información sin modificar el código existente.
- Ejecutarse en la terminal con menús para el cliente y para la administración..

**El sistema no puede (en esta etapa)**

- Ofrecer interfaz gráfica o web; se ejecuta desde la terminal.
- Exponer servicios web ni procesar pagos reales.
- Guardar información de forma permanente
- Atender a varios usuarios a la vez ni controlar acceso por roles.

## Usuarios del sistema

| Usuario                     | Qué hace                                                     |
|-----------------------------|--------------------------------------------------------------|
| Cliente / socio             | Se registra, compra productos, paga, revisa sus pedidos, contrata su membresía y escribe a soporte.                                                            |
| Administración del gimnasio | Agrega productos, cambia precios, revisa vencimientos, actualiza pedidos y responde tickets.                                                                  |

## Funcionalidades

1. Registro e inicio de sesión de clientes.
2. Catálogo de ropa, calzado y accesorios con filtros por categoría y por precio.
3. Inventario de suplementos con filtro por tipo y control de vencimiento.
4. Carrito de compras: agregar, quitar y calcular el total.
5. Pagos con tarjeta, transferencia o efectivo, con comprobante y reembolso.
6. Pedidos: confirmación de compra, 10 % de descuento para socios, historial, cambio de estado y cancelación.
7. Membresías mensual y anual: suscribirse, renovar, cambiar de plan y cancelar.
8. Atención al cliente: tickets de consulta, sugerencia, queja o reclamo, con respuesta y cierre.
9. Mi cuenta: cambiar nombre, correo y clave; ver historial de pagos.
10. Panel de administración.


## Módulos y paquetes

| Módulo del sistema         | Paquete Go    |                        Responsabilidad              |
|----------------------------|---------------|-----------------------------------------------------|
| Usuarios | usuarios | Cuentas de clientes: registro, inicio de sesión y datos básicos. |
| Catálogo de ropa y accesorios | catalogo | Ropa deportiva, calzado y accesorios (guantes, tomatodos, cinturones). |
| Suplementos alimenticios | suplementos | Proteínas, creatina, pre-entrenos, vitaminas. |
| Carrito de compras | carrito | Productos que el cliente va a comprar (ropa, accesorios y suplementos). |
| Pagos | pagos | Cobro simulado con tarjeta, transferencia o efectivo; comprobantes y reembolsos. |
| Pedidos | pedidos | Compra confirmada, descuento de socio y seguimiento del estado. |
| Suscripciones | suscripciones | Membresías del gimnasio. |
| Soporte | soporte | Consultas, sugerencias, quejas y reclamos de los clientes. |





## Funciones principales por módulo

### usuarios

| Función | Parámetros | Retorna | Qué hace |
|---|---|---|---|
| `NuevoUsuario` | `cedula, nombre, correo, clave string` | `*Usuario, error` | Constructor: crea un usuario validando cada dato. |
| `RegistrarUsuario` | `cedula, nombre, correo, clave string` | `*Usuario, error` | Registra un cliente; rechaza cédula o correo repetidos. |
| `IniciarSesion` | `correo, clave string` | `*Usuario, error` | Devuelve el usuario si las credenciales son correctas. |
| `BuscarUsuario` | `cedula string` | `*Usuario, error` | Busca un cliente por su cédula. |
| `ActualizarCorreo` | `cedula, correoNuevo string` | `error` | Cambia el correo si es válido y nadie más lo usa. |
| `EliminarUsuario` | `cedula string` | `error` | Elimina una cuenta. |
| `ListarUsuarios` | — | `[]*Usuario` | Lista los clientes ordenados por nombre. |
| `SetNombre` / `SetCorreo` | `valor string` | `error` | Setters que validan antes de cambiar el dato. |
| `SetClave` | `claveActual, claveNueva string` | `error` | Cambia la clave solo si se conoce la actual. |

### catalogo

| Función | Parámetros | Retorna | Qué hace |
|---|---|---|---|
| `AgregarProducto` | `codigo, nombre, categoria string, precio float64, cantidad int` | `*Articulo, error` | Registra un artículo nuevo. |
| `BuscarProducto` | `codigo string` | `*Articulo, error` | Busca un artículo por código. |
| `ActualizarPrecio` | `codigo string, precioNuevo float64` | `error` | Cambia el precio con el setter (rechaza valores ≤ 0). |
| `EliminarProducto` | `codigo string` | `error` | Retira un artículo. |
| `FiltrarProductos` | `criterio func(*Articulo) bool` | `[]*Articulo` | Función de orden superior: filtra con la regla recibida. |
| `ListarPorCategoria` | `categoria string` | `[]*Articulo` | Lista ropa, calzado o accesorios. |
| `HayStock` | `cantidad int` | `bool` | Indica si hay unidades suficientes. |
| `DescontarStock` | `cantidad int` | `error` | Resta unidades; devuelve `ErrorStock` si no alcanzan. |

### suplementos

| Función | Parámetros | Retorna | Qué hace |
|---|---|---|---|
| `AgregarSuplemento` | `codigo, nombre, tipo, sabor string, precio float64, cantidad int, vence string` | `*Suplemento, error` | Registra un suplemento con su fecha de vencimiento. |
| `BuscarSuplemento` | `codigo string` | `*Suplemento, error` | Busca un suplemento por código. |
| `ListarPorTipo` | `tipo string` | `[]*Suplemento` | Lista proteínas, creatinas, etc. |
| `ProximosAVencer` | `dias int` | `[]*Suplemento` | Lista los vencidos o que vencen en esos días. |
| `EstaVencido` | — | `bool` | Indica si ya pasó la fecha de vencimiento. |
| `SetVence` | `fecha string` | `error` | Cambia el vencimiento (formato AAAA-MM-DD). |

### carrito

| Función | Parámetros | Retorna | Qué hace |
|---|---|---|---|
| `NuevoCarrito` | `cedula string` | `*Carrito, error` | Crea el carrito de un cliente. |
| `AgregarAlCarrito` | `p Vendible, cantidad int` | `error` | Agrega un producto verificando el stock. |
| `QuitarDelCarrito` | `codigo string` | `error` | Quita un producto. |
| `Items` | — | `[]Item` | Devuelve una copia de las líneas del carrito. |
| `CalcularTotal` | — | `float64, error` | Suma los subtotales; error si está vacío. |

### pagos

| Función | Parámetros | Retorna | Qué hace |
|---|---|---|---|
| `NuevaTarjeta` | `numero, titular string` | `*Tarjeta, error` | Valida 16 dígitos y guarda solo los últimos 4. |
| `NuevaTransferencia` | `banco, referencia string` | `*Transferencia, error` | Crea un pago por transferencia. |
| `ProcesarPago` | `cedula, concepto string, monto float64, metodo MetodoPago` | `*Pago, error` | Cobra si el método lo autoriza y genera el comprobante. |
| `BuscarPago` | `id string` | `*Pago, error` | Busca un comprobante. |
| `ReembolsarPago` | `id string` | `error` | Devuelve el dinero (una sola vez). |
| `PagosDeUsuario` | `cedula string` | `[]*Pago` | Historial de pagos de un cliente. |

### pedidos

| Función | Parámetros | Retorna | Qué hace |
|---|---|---|---|
| `ConfirmarPedido` | `c *carrito.Carrito, metodo pagos.MetodoPago, esSocio bool` | `*Pedido, error` | Verifica stock, aplica descuento, cobra, descuenta inventario y vacía el carrito. |
| `BuscarPedido` | `id string` | `*Pedido, error` | Busca un pedido. |
| `HistorialPedidos` | `cedula string` | `[]*Pedido` | Pedidos de un cliente, del más reciente al más antiguo. |
| `ActualizarEstado` | `id, estado string` | `error` | Cambia a enviado o entregado. |
| `CancelarPedido` | `id string` | `*Pedido, error` | Cancela si no se ha enviado: reembolsa y repone stock. |
| `SetEstado` | `nuevo string` | `error` | Setter que solo permite avanzar de estado. |

### suscripciones

| Función | Parámetros | Retorna | Qué hace |
|---|---|---|---|
| `PlanesDisponibles` | — | `[]Plan` | Lista los planes mensual y anual. |
| `Suscribir` | `cedula string, plan Plan, metodo pagos.MetodoPago` | `*Suscripcion, *pagos.Pago, error` | Cobra el plan y crea la membresía. |
| `BuscarSuscripcion` | `cedula string` | `*Suscripcion, error` | Consulta la membresía de un cliente. |
| `RenovarSuscripcion` | `cedula string, metodo pagos.MetodoPago` | `*pagos.Pago, error` | Cobra otro periodo y extiende la fecha. |
| `CambiarPlan` | `cedula string, plan Plan` | `error` | Cambia de plan con el setter `SetPlan`. |
| `CancelarSuscripcion` | `cedula string` | `error` | Da de baja la membresía. |
| `EsSocioActivo` | `cedula string` | `bool` | Indica si el cliente tiene la membresía vigente. |

### soporte

| Función | Parámetros | Retorna | Qué hace |
|---|---|---|---|
| `CrearTicket` | `cedula, tipo, mensaje string` | `*Ticket, error` | Registra una consulta, sugerencia, queja o reclamo. |
| `BuscarTicket` | `id string` | `*Ticket, error` | Busca un ticket. |
| `ResponderTicket` | `id, respuesta string` | `error` | Guarda la respuesta del personal. |
| `CerrarTicket` | `id string` | `error` | Cierra el caso. |
| `TicketsDeUsuario` | `cedula string` | `[]*Ticket` | Tickets de un cliente. |
| `ListarPorEstado` | `estado string` | `[]*Ticket, error` | Tickets abiertos, respondidos o cerrados. |

### Encapsulación

- Todos los atributos de las clases están en **minúscula**: solo se ven dentro de su paquete.
- **Getters** con receptor de valor y sin la palabra `Get`, como recomienda la guía de Go: `Precio()`, no `GetPrecio()`.
- **Setters** con receptor **puntero** (`func (p *Producto) SetPrecio(...) error`): modifican el objeto original y **validan** antes de guardar. Si el dato no es válido devuelven un error y el campo no cambia.
- La clave del usuario no tiene getter; `Carrito.Items()` y `Pedido.Lineas()` devuelven copias.
```go
// Getter: receptor de valor, solo lee
func (p Producto) Precio() float64 { return p.precio }

// Setter: receptor puntero, valida y devuelve error
func (p *Producto) SetPrecio(precio float64) error {
    if precio <= 0 {
        return fmt.Errorf("%w: el precio debe ser mayor que cero", ErrDatoInvalido)
    }
    p.precio = precio
    return nil
}
```

### Incrustado de structs

Go no tiene herencia. `Producto` se incrusta en `Articulo` y en `Suplemento`,
que reciben sus campos y métodos. `Suplemento` redefine `HayStock` y
`DescontarStock` para no vender productos vencidos y luego llama al método
original con `s.Producto.DescontarStock(...)`.

### Manejo de errores

- Las funciones que pueden fallar devuelven `error` o `(valor, error)`, y quien las llama revisa `if err != nil`.
- **Ningún error se ignora ni se reemplaza con `_`**: siempre se muestra un mensaje o se toma una acción.
- Errores con `errors.New` y con contexto usando `fmt.Errorf("...: %w", err)`.
- Tipos de error propios que implementan la interfaz `error`: `ErrorValidacion`, `ErrorStock` y `ErrorPagoRechazado`. El programa los reconoce con `errors.As` y da una sugerencia.
- Acciones ante errores: si no hay stock suficiente se ofrecen las unidades disponibles; si la tarjeta rechaza el pago se ofrece otro método; si el inicio de sesión falla se permiten 3 intentos.
- `panic` + `recover`: cada opción del menú se ejecuta protegida; si ocurre un error grave el programa informa y sigue funcionando.

### Interfaces

| Interfaz | La cumplen | Para qué sirve |
|---|---|---|
| `carrito.Vendible` | `*catalogo.Articulo`, `*suplementos.Suplemento` | El carrito y los pedidos tratan igual a una camiseta y a una proteína. |
| `pagos.MetodoPago` | `Tarjeta`, `Transferencia`, `Efectivo` | La caja cobra sin saber la forma de pago; cada una aplica su regla. |
| `suscripciones.Plan` | `PlanMensual`, `PlanAnual` | Para agregar un plan nuevo basta con crear otro struct. |
| `error` (de Go) | `ErrorValidacion`, `ErrorStock`, `ErrorPagoRechazado` | Errores con datos adicionales. |
| `fmt.Stringer` (de Go) | `Usuario`, `Articulo`, `Suplemento`, `Pago`, `Pedido`, `Suscripcion`, `Ticket` | Se imprimen directamente con `fmt.Println`. |

En la terminal también se usan la **aserción de tipo** (`producto.(*suplementos.Suplemento)`)
y el **type switch** (`switch p := producto.(type)`) para mostrar datos según la clase concreta.


## Paquetes que se incorporan

No se usan paquetes de terceros; solo la biblioteca estándar de Go.

| Paquete | Uso |
|---|---|
| `fmt` | Mostrar mensajes en consola y crear errores con contexto (`fmt.Errorf`). |
| `errors` | Crear errores (`errors.New`) y reconocerlos (`errors.Is`, `errors.As`). |
| `strings` | Validar correos, limpiar y comparar textos. |
| `strconv` | Convertir lo que escribe el usuario a números. |
| `bufio` | Leer líneas completas desde el teclado. |
| `io`, `os` | Detectar el fin de la entrada y terminar el programa. |
| `sort` | Ordenar los listados. |
| `time` | Fechas de vencimiento, membresías, pagos y pedidos. |
| `math` | Redondear montos a centavos. |
| `unicode` | Verificar que la cédula y la tarjeta tengan solo dígitos. |
| `net/http` | (Etapa 2) Servidor web, rutas REST y cliente HTTP del simulador. |
| `encoding/json` | (Etapa 2) Serializar y deserializar las solicitudes y respuestas. |
| `sync`, `sync/atomic` | (Etapa 2) `RWMutex`, `WaitGroup` y contadores atómicos. |
| `embed`, `io/fs` | (Etapa 2) Incluir el sitio web dentro del ejecutable. |
| `context`, `os/signal`, `syscall` | (Etapa 2) Apagado ordenado con Ctrl+C. |
| `flag`, `runtime`, `log` | (Etapa 2) Opciones de arranque, estadísticas y registro de peticiones. |
| `testing`, `net/http/httptest` | (Etapa 2) Pruebas automatizadas. |

## Cómo ejecutarlo

Requisito: **Go 1.22 o superior**.

```bash
cd sistema-de-e-commerce
go build ./...                            # comprueba que todos los paquetes compilan
go run .                                  # sistema en la terminal (Etapa 1)
go run . -web                             # sitio web en http://localhost:8080 (Etapa 2)
go run . -web -puerto 9090 -latencia 0s   # otro puerto y sin latencia bancaria simulada
go run . -simular -clientes 20            # (otra terminal) 20 compras simultáneas de A001
go test -race ./...                       # todas las pruebas con detector de carreras
go test -cover ./...                      # cobertura
```

- Cliente de prueba: `prueba1@correo.com` / `clave123`
- Clave del panel de administración: `admin123`
- Productos de ejemplo: R001 a R003, C001, A001 a A003 y S001 a S005 (S003 está vencido a propósito).

## ¿Por qué maps, slices o arrays?

Para cada colección se eligió la estructura según **cómo se va a usar**:

- **Map** cuando los datos se buscan por una **clave única** (cédula o código).
- **Slice** cuando importa el **orden** (historiales) o la lista es **corta**.
- **Array** cuando la cantidad de elementos es **fija** y no va a cambiar.

### Maps

| Colección | Tipo | Justificación |
|---|---|---|
| `Registro.usuarios` | `map[string]*Usuario` | El inicio de sesión, el carrito, los pedidos y la membresía buscan al cliente por su **cédula**. Con un map la búsqueda es directa (no hay que recorrer a todos los usuarios) y una cédula repetida se detecta con solo preguntar si la clave ya existe. |
| `Catalogo.articulos` | `map[string]*Articulo` | Los artículos se buscan siempre por **código** (R001, C001, A001…) al agregarlos al carrito o cambiar su precio. El map evita códigos repetidos y da acceso inmediato. |
| `Inventario.suplementos` | `map[string]*Suplemento` | Misma razón que el catálogo: búsqueda por código (S001…S005) y control de duplicados. |
| `Gestor.suscripciones` | `map[string]*Suscripcion` | Cada cliente tiene **como máximo una** membresía, así que la cédula es la clave natural. |
| `Aplicacion.carritos` | `map[string]*carrito.Carrito` | Un carrito por cliente, encontrado al instante con su cédula. |
| `transiciones` (pedidos) | `map[string][]string` | Relaciona cada estado con los estados a los que puede pasar (pagado → enviado o cancelado). La regla se consulta con `transiciones[estadoActual]`, sin una cadena de `if`. |
| `categoriasValidas`, `tiposValidos` | `map[string]bool` | Funcionan como un **conjunto**: validar una categoría o un tipo de suplemento es preguntar `categoriasValidas[c]`. |
| Secciones del reporte web | `map[string]any` | Cada sección tiene datos distintos (números, listas, conteos). El map se convierte directamente en un objeto JSON. |

### Slices

| Colección | Tipo | Justificación |
|---|---|---|
| `Carrito.items` | `[]*Item` | El carrito se muestra **en el orden** en que el cliente agregó los productos. Es una lista corta, así que recorrerla para buscar un código es rápido. |
| `Pedido.lineas` | `[]Linea` | Es una copia **fija y ordenada** del carrito en el momento de la compra. |
| `GestorPedidos.pedidos` | `[]*Pedido` | Es un **historial cronológico** (PED-0001, PED-0002…): cada pedido nuevo se agrega al final con `append`. |
| `Caja.pagos` | `[]*Pago` | Registro histórico de cobros en orden de llegada (PAG-0001…), necesario para el historial de pagos. |
| `MesaAyuda.tickets` | `[]*Ticket` | Los tickets se atienden en **orden de llegada** (TCK-0001…). |
| `TiposValidos` (soporte) | `[]string` | Es un slice y no un array porque el gimnasio podría **agregar tipos** de ticket en el futuro. |
| `PlanesDisponibles()` | `[]Plan` | Devuelve los planes como la **interfaz `Plan`** para recorrerlos con `for range` y publicarlos en la web. |

### Array

| Colección | Tipo | Justificación |
|---|---|---|
| `EstadosTicket` | `[3]string` | Un ticket solo puede estar abierto, respondido o cerrado. La cantidad es **fija**, así que el tamaño forma parte del tipo y el compilador lo garantiza. |

### Ventajas y desventajas consideradas

- **Map**: búsqueda inmediata por clave, pero **no conserva el orden**. Por eso, al listar usuarios, artículos o suplementos, primero se copian los valores a un slice y se ordenan con `sort`.
- **Slice**: conserva el orden y crece con `append`, pero buscar un elemento obliga a **recorrerlo**. Se aceptó porque esas listas son cortas o se consultan por cliente.
- **Array**: tamaño fijo y seguro, pero no puede crecer.    Solo se usó donde la cantidad nunca cambia.


## Sitio web

| Sección | Qué permite |
|---|---|
| Tienda | Ver y filtrar artículos y suplementos; agregar al carrito. |
| Carrito | Quitar productos, elegir método de pago y confirmar (10 % de descuento a socios). |
| Mis pedidos | Historial y cancelación con reembolso. |
| Membresía | Suscribirse, renovar, cambiar de plan y cancelar. |
| Soporte | Crear tickets y ver respuestas. |
| Mi cuenta | Datos, cambio de correo e historial de pagos. |
| Administración | Reporte concurrente, pedidos, tickets, alta de artículos, suplementos por vencer. |
| Concurrencia | N compras simultáneas del mismo artículo y estadísticas del servidor en vivo. |

## Los 8 servicios web de las distintitas funcionalidades del aplicativo

El sistema publica 35 servicios REST (tabla completa en
[Servicios REST](#servicios-rest-json)). Estos 8 cubren una funcionalidad distinta
cada uno; todos reciben y devuelven **JSON**:

| # | Servicio | Funcionalidad | Paquete |
|---|---|---|---|
| 1 | `POST /api/usuarios` | Registrar un cliente | usuarios |
| 2 | `GET /api/articulos?categoria=&precio_max=` | Consultar y filtrar el catálogo | catalogo |
| 3 | `GET /api/suplementos?tipo=` | Consultar suplementos y su vencimiento | suplementos |
| 4 | `POST /api/usuarios/{cedula}/carrito` | Agregar productos al carrito | carrito |
| 5 | `POST /api/usuarios/{cedula}/pedidos` | Pagar y confirmar la compra | pedidos + pagos |
| 6 | `POST /api/usuarios/{cedula}/suscripcion` | Contratar la membresía | suscripciones |
| 7 | `POST /api/usuarios/{cedula}/tickets` | Enviar una consulta o reclamo | soporte |
| 8 | `GET /api/admin/reporte` | Reporte del negocio calculado con goroutines | todos |

## Servicios REST (JSON)

| Método y ruta | Acción |
|---|---|
| `POST /api/usuarios` · `POST /api/login` | Registro e inicio de sesión |
| `GET /api/usuarios/{cedula}` · `PUT …/correo` | Consultar cliente · cambiar correo |
| `GET /api/articulos?categoria=&precio_max=` · `GET /api/articulos/{codigo}` | Catálogo |
| `GET /api/suplementos?tipo=` · `GET /api/suplementos/{codigo}` | Suplementos |
| `GET` · `POST /api/usuarios/{cedula}/carrito` · `DELETE …/carrito/{codigo}` | Carrito |
| `POST` · `GET /api/usuarios/{cedula}/pedidos` · `DELETE …/pedidos/{id}` | Comprar, historial, cancelar |
| `GET /api/usuarios/{cedula}/pagos` | Historial de pagos |
| `GET /api/planes` · `GET`/`POST`/`DELETE …/suscripcion` · `POST …/suscripcion/renovar` · `PUT …/suscripcion/plan` | Membresía |
| `POST` · `GET /api/usuarios/{cedula}/tickets` | Soporte |
| `POST /api/admin/articulos` · `PUT …/{codigo}/precio` · `POST …/{codigo}/reponer` | Administración del catálogo |
| `POST /api/admin/suplementos` · `GET …/suplementos/por-vencer?dias=` | Administración de suplementos |
| `GET /api/admin/pedidos` · `PUT …/pedidos/{id}/estado` | Administración de pedidos |
| `GET /api/admin/tickets?estado=` · `PUT …/{id}/respuesta` · `PUT …/{id}/cerrar` | Administración de tickets |
| `GET /api/admin/reporte` | Reporte concurrente |
| `GET /api/estadisticas` | Contadores atómicos del servidor |

Ejemplo:

```bash
curl -X POST localhost:8080/api/usuarios/1104116081/carrito -d '{"codigo":"R001","cantidad":2}'
curl -X POST localhost:8080/api/usuarios/1104116081/pedidos \
     -d '{"metodo_pago":{"tipo":"transferencia","banco":"Pichincha","referencia":"778899"}}'
```

Los errores siempre llegan como `{"error": "mensaje"}` con su código:
**400** dato no válido · **401** clave incorrecta · **402** pago rechazado ·
**404** no existe · **409** conflicto (sin stock, vencido, repetido, transición inválida).

## Serialización JSON

Las clases mantienen sus campos privados, y `encoding/json` solo lee campos
públicos; por eso `web_json.go` define **DTO** con etiquetas (`json:"codigo"`,
`omitempty`) que se llenan con los getters. `json.Marshal` / `json.Unmarshal`
en Go, `JSON.stringify` / `res.json()` en el navegador. El DTO de usuario no
tiene clave: la clave nunca sale del servidor.




## Conclusión reflexiva

El desarrollo de este proyecto me permitió comprender la importancia de la Programación Orientada a Objetos (POO) en la creación de sistemas organizados, seguros y fáciles de mantener. Uno de los principales aprendizajes fue reconocer que una buena estructura del programa permite modificar o ampliar sus funcionalidades sin afectar directamente la lógica principal del sistema. Asimismo, comprendí la importancia de utilizar mecanismos de sincronización en Go para evitar conflictos cuando varios usuarios acceden simultáneamente a los mismos recursos, así como el uso de DTO y JSON para intercambiar información sin comprometer el encapsulamiento de los datos.

Durante el desarrollo también se presentaron dificultades que permitieron fortalecer mis conocimientos, especialmente al identificar errores relacionados con la concurrencia, la sincronización de datos y la integración de los diferentes componentes. Estas situaciones me enseñaron que un programa puede aparentemente funcionar de manera correcta y, aun así, presentar errores que solo se detectan mediante pruebas específicas. Por ello, comprendí la importancia de verificar, compilar y probar constantemente cada modificación realizada.

Finalmente, considero que los conocimientos adquiridos tienen una aplicación más amplia que el sistema desarrollado, ya que pueden utilizarse en diferentes entornos donde varios usuarios necesitan acceder a recursos compartidos de manera simultánea. Como estudiante de ciberseguridad, este trabajo también me permitió valorar la importancia de desarrollar aplicaciones que no solo cumplan con sus funciones, sino que mantengan la integridad de la información, protejan los datos y permitan futuras mejoras, como la incorporación de bases de datos, mecanismos de autenticación y servicios desplegados en la nube.
