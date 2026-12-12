package usuarios

// Pruebas unitarias del paquete usuarios.
// Ejecutar: go test ./usuarios -v

import (
	"errors"
	"testing"
)

// TestNuevoUsuarioValidaciones es una prueba "de tabla": cada fila es un caso.
func TestNuevoUsuarioValidaciones(t *testing.T) {
	casos := []struct {
		nombreCaso                    string
		cedula, nombre, correo, clave string
		campoConError                 string // "" si debe crearse sin error
	}{
		{"datos correctos", "1104116081", "Bryan Mereci", "prueba1@correo.com", "clave123", ""},
		{"cédula corta", "123", "Bryan Mereci", "prueba1@correo.com", "clave123", "cédula"},
		{"cédula con letras", "11041160BM", "Bryan Mereci", "prueba1@correo.com", "clave123", "cédula"},
		{"nombre muy corto", "1104116081", "Al", "prueba1@correo.com", "clave123", "nombre"},
		{"correo sin arroba", "1104116081", "Bryan Mereci", "prueba1correo.com", "clave123", "correo"},
		{"clave corta", "1104116081", "Bryan Mereci", "prueba1@correo.com", "123", "clave"},
	}
	for _, c := range casos {
		t.Run(c.nombreCaso, func(t *testing.T) {
			u, err := NuevoUsuario(c.cedula, c.nombre, c.correo, c.clave)
			if c.campoConError == "" {
				if err != nil {
					t.Fatalf("no se esperaba error y llegó: %v", err)
				}
				if u.Cedula() != c.cedula || u.Nombre() != c.nombre {
					t.Errorf("datos mal guardados: %v", u)
				}
				return
			}
			var ev ErrorValidacion
			if !errors.As(err, &ev) {
				t.Fatalf("se esperaba ErrorValidacion y llegó %T (%v)", err, err)
			}
			if ev.Campo != c.campoConError {
				t.Errorf("campo con error = %q, se esperaba %q", ev.Campo, c.campoConError)
			}
		})
	}
}

func TestRegistroEIniciarSesion(t *testing.T) {
	r := NuevoRegistro()
	if _, err := r.RegistrarUsuario("1104116081", "Bryan Mereci", "prueba1@correo.com", "clave123"); err != nil {
		t.Fatalf("registro: %v", err)
	}
	// Cédula repetida
	if _, err := r.RegistrarUsuario("1104116081", "Otra Persona", "otra@correo.com", "clave123"); !errors.Is(err, ErrUsuarioExiste) {
		t.Errorf("se esperaba ErrUsuarioExiste, llegó %v", err)
	}
	// Correo repetido
	if _, err := r.RegistrarUsuario("0912345678", "Otra Persona", "prueba1@correo.com", "clave123"); !errors.Is(err, ErrCorreoRegistrado) {
		t.Errorf("se esperaba ErrCorreoRegistrado, llegó %v", err)
	}
	// Inicio de sesión correcto e incorrecto
	u, err := r.IniciarSesion("prueba1@correo.com", "clave123")
	if err != nil || u.Nombre() != "Bryan Mereci" {
		t.Errorf("inicio de sesión correcto falló: %v", err)
	}
	if _, err := r.IniciarSesion("prueba1@correo.com", "otra"); !errors.Is(err, ErrCredenciales) {
		t.Errorf("se esperaba ErrCredenciales, llegó %v", err)
	}
}

func TestSettersYActualizarCorreo(t *testing.T) {
	r := NuevoRegistro()
	u, err := r.RegistrarUsuario("1104116081", "Bryan Mereci", "prueba1@correo.com", "clave123")
	if err != nil {
		t.Fatal(err)
	}
	if err := u.SetNombre("A"); err == nil {
		t.Error("SetNombre debió rechazar un nombre de una letra")
	}
	if err := u.SetClave("incorrecta", "nueva123"); !errors.Is(err, ErrClaveIncorrecta) {
		t.Errorf("SetClave con clave actual incorrecta: %v", err)
	}
	if err := u.SetClave("clave123", "nueva123"); err != nil || !u.VerificarClave("nueva123") {
		t.Errorf("SetClave correcto falló: %v", err)
	}
	if err := r.ActualizarCorreo("1104116081", "bryan.mereci@correo.com"); err != nil {
		t.Fatalf("ActualizarCorreo: %v", err)
	}
	if u.Correo() != "bryan.mereci@correo.com" {
		t.Errorf("correo no cambió: %s", u.Correo())
	}
	if err := r.ActualizarCorreo("0000000000", "x@correo.com"); !errors.Is(err, ErrUsuarioNoEncontrado) {
		t.Errorf("se esperaba ErrUsuarioNoEncontrado, llegó %v", err)
	}
}

