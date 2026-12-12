// Package usuarios maneja las cuentas de los clientes del gimnasio:
// registro, inicio de sesión y datos básicos.
//
// Clases (structs) de este paquete:
//   - Usuario:  representa a un cliente (cédula, nombre, correo y clave).
//   - Registro: guarda a todos los usuarios y permite registrarlos,
//     buscarlos, iniciar sesión, actualizarlos y eliminarlos.
//
// Tipo de error propio:
//   - ErrorValidacion: indica qué campo no pasó una validación y por qué.
package usuarios

import (
	"errors"  // errors.New crea errores simples con un mensaje
	"fmt"     // fmt.Sprintf y fmt.Errorf arman textos y errores con datos
	"sort"    // sort.Slice ordena la lista de usuarios
	"strings" // funciones para limpiar y revisar textos
	"unicode" // unicode.IsDigit revisa si un carácter es un número
)

// =====================================================================
// ERRORES DEL PAQUETE
// =====================================================================

// Errores "fijos" del paquete. Se declaran como variables exportadas
// (con mayúscula) para que el programa principal pueda compararlos con
// errors.Is y mostrar un mensaje o tomar una acción según el caso.
var (
	ErrUsuarioExiste       = errors.New("ya existe un usuario con esa cédula")
	ErrCorreoRegistrado    = errors.New("ese correo ya está registrado por otro usuario")
	ErrUsuarioNoEncontrado = errors.New("usuario no encontrado")
	ErrCredenciales        = errors.New("correo o clave incorrectos")
	ErrClaveIncorrecta     = errors.New("la clave actual no es correcta")
)

// ErrorValidacion es un tipo de error propio. Implementa la interfaz
// error de Go porque tiene el método Error() string.
// Guarda el campo que falló y el motivo, para dar un mensaje claro.
// Sus campos son públicos a propósito: un error es un dato de solo lectura
// que el programa principal consulta (con errors.As) para dar un mensaje claro.
type ErrorValidacion struct {
	Campo  string // nombre del dato que no es válido (ej. "cédula")
	Motivo string // explicación de por qué no es válido
}

// Error devuelve el texto del error. Al tener este método,
// ErrorValidacion cumple la interfaz error y se puede devolver como tal.
func (e ErrorValidacion) Error() string {
	return fmt.Sprintf("dato no válido (%s): %s", e.Campo, e.Motivo)
}

// =====================================================================
// CLASE Usuario
// =====================================================================

// Usuario representa a un cliente del gimnasio.
// Todos sus campos empiezan con minúscula: son privados del paquete
// (encapsulación). Desde fuera solo se leen con los getters y solo se
// cambian con los setters, que validan los datos antes de guardarlos.
type Usuario struct {
	cedula string // identificador único del cliente (10 dígitos)
	nombre string // nombre completo
	correo string // correo electrónico, se usa para iniciar sesión
	clave  string // clave de acceso; no tiene getter para no exponerla
}

// NuevoUsuario es el constructor de la clase Usuario.
// Crea el objeto vacío y llena cada campo con su setter, así las
// validaciones están escritas una sola vez. Si algún dato no es válido
// devuelve nil y el error; si todo está bien devuelve el usuario y nil.
func NuevoUsuario(cedula, nombre, correo, clave string) (*Usuario, error) {
	u := &Usuario{} // & crea el objeto y devuelve su dirección (puntero)

	// La cédula no tiene setter público porque no debe cambiar después
	// de crear la cuenta; por eso se valida con un método privado.
	if err := u.setCedula(cedula); err != nil {
		return nil, err
	}
	if err := u.SetNombre(nombre); err != nil {
		return nil, err
	}
	if err := u.SetCorreo(correo); err != nil {
		return nil, err
	}
	if err := validarClave(clave); err != nil {
		return nil, err
	}
	u.clave = clave
	return u, nil
}

// ---------- Getters: receptor de valor (u Usuario), solo leen ----------
// Siguiendo la guía de Go, el getter se llama igual que el dato,
// sin la palabra "Get": Nombre() y no GetNombre().

// Cedula devuelve la cédula del usuario.
func (u Usuario) Cedula() string { return u.cedula }

// Nombre devuelve el nombre del usuario.
func (u Usuario) Nombre() string { return u.nombre }

// Correo devuelve el correo del usuario.
func (u Usuario) Correo() string { return u.correo }

// VerificarClave compara la clave recibida con la guardada.
// La clave nunca sale del objeto: solo se responde verdadero o falso.
func (u Usuario) VerificarClave(clave string) bool { return u.clave == clave }

// String permite imprimir el usuario directamente con fmt.Println.
func (u Usuario) String() string {
	return fmt.Sprintf("%s | cédula %s | %s", u.nombre, u.cedula, u.correo)
}

// ---------- Setters: receptor puntero (u *Usuario), modifican ----------
// El receptor es un puntero para que el cambio quede en el objeto
// original y no en una copia. Cada setter valida y devuelve un error;
// si el dato no es válido, el campo NO se modifica.

// setCedula valida que la cédula tenga exactamente 10 dígitos.
func (u *Usuario) setCedula(cedula string) error {
	cedula = strings.TrimSpace(cedula) // quita espacios al inicio y al final
	if len(cedula) != 10 {
		return ErrorValidacion{Campo: "cédula", Motivo: "debe tener 10 dígitos"}
	}
	// Se recorre la cédula carácter por carácter para verificar que sean números.
	for _, caracter := range cedula {
		if !unicode.IsDigit(caracter) {
			return ErrorValidacion{Campo: "cédula", Motivo: "solo puede contener números"}
		}
	}
	u.cedula = cedula
	return nil
}

// SetNombre cambia el nombre; no acepta textos vacíos ni muy cortos.
func (u *Usuario) SetNombre(nombre string) error {
	nombre = strings.TrimSpace(nombre)
	if len([]rune(nombre)) < 3 { // []rune cuenta letras con tilde como una sola
		return ErrorValidacion{Campo: "nombre", Motivo: "debe tener al menos 3 letras"}
	}
	u.nombre = nombre
	return nil
}

// SetCorreo cambia el correo; debe tener una @ y un punto después de ella.
func (u *Usuario) SetCorreo(correo string) error {
	correo = strings.ToLower(strings.TrimSpace(correo))
	posicionArroba := strings.Index(correo, "@") // -1 si no hay @
	if posicionArroba < 1 || !strings.Contains(correo[posicionArroba:], ".") {
		return ErrorValidacion{Campo: "correo", Motivo: "debe tener el formato nombre@dominio.com"}
	}
	u.correo = correo
	return nil
}

// SetClave cambia la clave, pero solo si se conoce la clave actual.
func (u *Usuario) SetClave(claveActual, claveNueva string) error {
	if !u.VerificarClave(claveActual) {
		return ErrClaveIncorrecta
	}
	if err := validarClave(claveNueva); err != nil {
		return err
	}
	u.clave = claveNueva
	return nil
}

// validarClave es una función privada (minúscula) usada por el
// constructor y por SetClave para no repetir la misma regla.
func validarClave(clave string) error {
	if len(clave) < 6 {
		return ErrorValidacion{Campo: "clave", Motivo: "debe tener al menos 6 caracteres"}
	}
	return nil
}

// =====================================================================
// CLASE Registro
// =====================================================================

// Registro guarda todos los usuarios del sistema.
// Usa un map (diccionario) cuya clave es la cédula, para encontrar a
// un usuario de forma inmediata. El map es privado: solo se modifica
// mediante los métodos de Registro.
type Registro struct {
	// Se usa un MAP (cédula → usuario) porque casi todas las operaciones buscan
	// por cédula: con un map la búsqueda es directa (O(1)) y la cédula repetida
	// se detecta con solo preguntar si la clave existe. No importa el orden.
	usuarios map[string]*Usuario
}

// NuevoRegistro crea un registro vacío. make inicializa el map;
// sin esto, intentar guardar en él provocaría un error de ejecución.
func NuevoRegistro() *Registro {
	return &Registro{usuarios: make(map[string]*Usuario)}
}

// RegistrarUsuario crea un usuario con los datos recibidos y lo guarda.
// Pasos:
//  1. El constructor valida cada dato.
//  2. Se revisa que la cédula no exista.
//  3. Se revisa que el correo no lo use otra persona.
func (r *Registro) RegistrarUsuario(cedula, nombre, correo, clave string) (*Usuario, error) {
	nuevo, err := NuevoUsuario(cedula, nombre, correo, clave)
	if err != nil {
		return nil, err
	}
	if _, existe := r.usuarios[nuevo.cedula]; existe {
		return nil, ErrUsuarioExiste
	}
	if r.correoEnUso(nuevo.correo, "") {
		return nil, ErrCorreoRegistrado
	}
	r.usuarios[nuevo.cedula] = nuevo
	return nuevo, nil
}

// IniciarSesion busca un usuario con ese correo y esa clave.
// Por seguridad no dice cuál de los dos datos falló.
func (r *Registro) IniciarSesion(correo, clave string) (*Usuario, error) {
	correo = strings.ToLower(strings.TrimSpace(correo))
	for _, u := range r.usuarios {
		if u.correo == correo && u.VerificarClave(clave) {
			return u, nil
		}
	}
	return nil, ErrCredenciales
}

// BuscarUsuario devuelve el usuario que tiene esa cédula.
func (r *Registro) BuscarUsuario(cedula string) (*Usuario, error) {
	u, existe := r.usuarios[strings.TrimSpace(cedula)]
	if !existe {
		return nil, fmt.Errorf("%w: %s", ErrUsuarioNoEncontrado, cedula)
	}
	return u, nil
}

// ActualizarCorreo cambia el correo de un usuario. Antes de llamar al
// setter revisa que ningún otro cliente tenga ese correo.
func (r *Registro) ActualizarCorreo(cedula, correoNuevo string) error {
	u, err := r.BuscarUsuario(cedula)
	if err != nil {
		return err
	}
	if r.correoEnUso(strings.ToLower(strings.TrimSpace(correoNuevo)), cedula) {
		return ErrCorreoRegistrado
	}
	return u.SetCorreo(correoNuevo)
}

// EliminarUsuario borra la cuenta con esa cédula.
func (r *Registro) EliminarUsuario(cedula string) error {
	if _, existe := r.usuarios[cedula]; !existe {
		return fmt.Errorf("%w: %s", ErrUsuarioNoEncontrado, cedula)
	}
	delete(r.usuarios, cedula)
	return nil
}

// ListarUsuarios devuelve todos los usuarios ordenados por nombre.
func (r *Registro) ListarUsuarios() []*Usuario {
	lista := make([]*Usuario, 0, len(r.usuarios))
	for _, u := range r.usuarios {
		lista = append(lista, u)
	}
	// sort.Slice recibe una función que dice cuándo un elemento va antes que otro.
	sort.Slice(lista, func(i, j int) bool { return lista[i].nombre < lista[j].nombre })
	return lista
}

// correoEnUso indica si otro usuario (distinto de cedulaPropia) ya tiene ese correo.
func (r *Registro) correoEnUso(correo, cedulaPropia string) bool {
	for _, u := range r.usuarios {
		if u.correo == correo && u.cedula != cedulaPropia {
			return true
		}
	}
	return false
}
