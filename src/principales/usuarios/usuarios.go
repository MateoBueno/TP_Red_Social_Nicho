// Package usuarios implementa la lógica de manejo, registro y administración de usuarios del sistema.
// Ofrece funcionalidades para registrar, buscar, activar, desactivar y eliminar usuarios,
// así como mantener índices eficientes para búsquedas por email.
package usuarios

import (
	"errors"
	"strings"
	"time"
)

//
// ======================
//  ESTRUCTURA PRINCIPAL
// ======================
//

// Usuario representa a un usuario registrado en el sistema.
type Usuario struct {
	id        int      // Identificador único del usuario
	nombre    string   // nombre del usuario
	email     string   // email del usuario
	clave     string   // clave de acceso (contraseña)
	fechaAlta string   // Fecha de registro
	intereses []string // Lista de intereses del usuario
	activo    bool     // Estado del usuario (true = activo, false = inactivo)
}

//
// =================
//  MÉTODOS USUARIO
// =================
//

// Registrar agrega un nuevo usuario al sistema.
// Valida los datos ingresados, asigna un id único y actualiza los índices.
// Complejidad: O(1)
func Registrar(g *GestorDeUsuarios, nombre, email, clave string, intereses []string) (*Usuario, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	if nombre == "" {
		return nil, errors.New("nombre no válido")
	}
	if !g.esEmailValido(email) {
		return nil, errors.New("email no válido")
	}
	if _, existe := g.emailIndex[email]; existe {
		return nil, errors.New("ya existe un usuario con ese email")
	}
	if !g.claveValida(clave) {
		return nil, errors.New("clave no válida (debe tener entre 6 y 10 caracteres, una mayúscula y un número)")
	}
	if g.claveYaRegistrada(clave) {
		return nil, errors.New("la clave ya esta registrada")
	}

	g.ultimoID++
	u := &Usuario{
		id:        g.ultimoID,
		nombre:    nombre,
		email:     email,
		clave:     clave,
		activo:    true,
		intereses: normalizarIntereses(intereses),
		fechaAlta: time.Now().Format("02-01-2006"),
	}

	g.usuarios[u.id] = u
	g.emailIndex[email] = u
	return u, nil
}

// AgregarInteres agrega un nuevo interés al usuario si no existe.
func (u *Usuario) AgregarInteres(nuevoInteres string) {
	nuevoInteres = strings.ToLower(strings.TrimSpace(nuevoInteres))
	for _, i := range u.intereses {
		if i == nuevoInteres {
			return
		}
	}
	u.intereses = append(u.intereses, nuevoInteres)
}

// ObtenerID retorna el identificador único del usuario.
func (u *Usuario) ObtenerID() int {
	return u.id
}

// ObtenerEmail retorna el email del usuario.
func (u *Usuario) ObtenerEmail() string {
	return u.email
}

func (u *Usuario) ObtenerNombre() string {
	return u.nombre
}

func (u *Usuario) ObtenerIntereses() []string {
	return u.intereses
}

func (u *Usuario) ObtenerClave() string {
	return u.clave
}

func (u *Usuario) ObtenerEstado() bool {
	return u.activo
}

func (u *Usuario) ObtenerFechaAlta() string {
	return u.fechaAlta
}

//
// =====================
//   FUNCION PRIVADAS
// =====================
//

// normalizarIntereses limpia y estandariza los intereses del usuario.
func normalizarIntereses(intereses []string) []string {
	var resultado []string
	for _, i := range intereses {
		i = strings.ToLower(strings.TrimSpace(i))
		if i != "" {
			resultado = append(resultado, i)
		}
	}
	return resultado
}
