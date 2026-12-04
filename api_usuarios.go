package main

import (
	"net/http"

	"fitmarket/usuarios"
)

// Cuerpos JSON que reciben los servicios de usuarios.
type solicitudRegistro struct {
	Cedula string `json:"cedula"`
	Nombre string `json:"nombre"`
	Correo string `json:"correo"`
	Clave  string `json:"clave"`
}

type solicitudLogin struct {
	Correo string `json:"correo"`
	Clave  string `json:"clave"`
}

type solicitudCorreo struct {
	Correo string `json:"correo"`
}

// registrarUsuario — POST /api/usuarios
// Crea el usuario con el constructor (que valida los datos) y lo agrega con
// Registro.RegistrarUsuario, que rechaza cédulas o correos repetidos.
func (s *Servidor) registrarUsuario(w http.ResponseWriter, r *http.Request) {
	var datos solicitudRegistro
	if err := leerJSON(r, &datos); err != nil {
		escribirError(w, err)
		return
	}
	u, err := usuarios.NuevoUsuario(datos.Cedula, datos.Nombre, datos.Correo, datos.Clave)
	if err != nil {
		escribirError(w, err)
		return
	}
	if err := s.registro.RegistrarUsuario(u); err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusCreated, aUsuarioJSON(u))
}

// iniciarSesion — POST /api/login
// Devuelve los datos del usuario si el correo y la clave son correctos (401 si no).
func (s *Servidor) iniciarSesion(w http.ResponseWriter, r *http.Request) {
	var datos solicitudLogin
	if err := leerJSON(r, &datos); err != nil {
		escribirError(w, err)
		return
	}
	u, err := s.registro.IniciarSesion(datos.Correo, datos.Clave)
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, aUsuarioJSON(u))
}

// consultarUsuario — GET /api/usuarios/{cedula}
func (s *Servidor) consultarUsuario(w http.ResponseWriter, r *http.Request) {
	u, err := s.registro.ConsultarUsuario(r.PathValue("cedula"))
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, aUsuarioJSON(u))
}

// actualizarCorreo — PUT /api/usuarios/{cedula}/correo  {"correo":"nuevo@correo.com"}
// Registro.ActualizarCorreo usa el setter SetCorreo: si el correo no es válido
// o ya lo tiene otro usuario, nada cambia.
func (s *Servidor) actualizarCorreo(w http.ResponseWriter, r *http.Request) {
	var datos solicitudCorreo
	if err := leerJSON(r, &datos); err != nil {
		escribirError(w, err)
		return
	}
	u, err := s.registro.ActualizarCorreo(r.PathValue("cedula"), datos.Correo)
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, aUsuarioJSON(u))
}
