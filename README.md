#                        # sistema-de-e-commerce
 

Sistema de gestión escrito en **Go** que permite a los clientes de un gimnasio
**registrarse**, **consultar ropa deportiva, accesorios y suplementos**,
**armar su carrito de compras**, **gestionar su membresía mensual o anual**, **pagar**, **dar seguimiento a los productos** y **comunicarse con atención al cliente**

## Objetivos

**Objetivo general**

Planificar y estructurar un sistema de gestión de software en Go con enfoque de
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



