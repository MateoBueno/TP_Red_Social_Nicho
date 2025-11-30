package usuarios

import (
	"errors"
	"regexp"
	"strings"
)

// GestorDeUsuarios administra un conjunto de usuarios en memoria.
// Mantiene tanto un mapa por id como un índice hash por email para búsquedas eficientes.
type GestorDeUsuarios struct {
	usuarios   map[int]*Usuario    // Mapa principal por id
	emailIndex map[string]*Usuario // Índice hash por email
	ultimoID   int                 // Último id asignado
}

// ResetUsers limpia el gestor de usuarios para empezar desde cero.
func (g *GestorDeUsuarios) ResetUsers() {
	g.usuarios = make(map[int]*Usuario)
	g.emailIndex = make(map[string]*Usuario)
	g.ultimoID = 0
}

//
// =====================
// CONSTRUCTOR DE GESTOR
// =====================
//

// NewGestorDeUsuarios crea e inicializa un nuevo gestor de usuarios.
func NewGestorDeUsuarios() *GestorDeUsuarios {
	return &GestorDeUsuarios{
		usuarios:   make(map[int]*Usuario),
		emailIndex: make(map[string]*Usuario),
	}
}

// ObtenerUsuarioPorEmail busca un usuario en el índice hash por su email.
// Complejidad: O(1)
func (g *GestorDeUsuarios) ObtenerUsuarioPorEmail(email string) (*Usuario, error) {
	u, existe := g.emailIndex[strings.ToLower(strings.TrimSpace(email))]
	if !existe {
		return nil, errors.New("usuario no encontrado")
	}
	return u, nil
}

// ObtenerUsuarioPorID devuelve un usuario por su id.
// Complejidad: O(1)
func (g *GestorDeUsuarios) ObtenerUsuarioPorID(id int) (*Usuario, error) {
	if id <= 0 {
		return nil, errors.New("id incorrecto, debe ser mayor a 0")
	}

	u, existe := g.usuarios[id]
	if !existe {
		return nil, errors.New("usuario no encontrado")
	}
	return u, nil
}

// EliminarUsuario elimina físicamente un usuario del sistema (por id).
// Borra su entrada de ambos mapas para mantener coherencia.
// Complejidad: O(1)
func (g *GestorDeUsuarios) eliminarUsuario(id int) error {
	if id <= 0 {
		return errors.New("id incorrecto, debe ser mayor a 0")
	}

	u, existe := g.usuarios[id]
	if !existe {
		return errors.New("usuario no encontrado")
	}
	delete(g.emailIndex, strings.ToLower(u.email))
	delete(g.usuarios, id)

	u.id = 0
	u.nombre = ""
	u.email = ""
	u.clave = ""
	u.fechaAlta = ""
	u.intereses = nil
	u.activo = false

	return nil
}

// ActualizarEmail permite cambiar el email de un usuario, actualizando el índice hash.
// Complejidad: O(1)
func (g *GestorDeUsuarios) actualizarEmail(id int, nuevoEmail string) error {
	if id <= 0 {
		return errors.New("id incorrecto, debe ser mayor a 0")
	}

	u, existe := g.usuarios[id]
	if !existe {
		return errors.New("usuario no encontrado")
	}

	nuevoEmail = strings.ToLower(strings.TrimSpace(nuevoEmail))
	if !g.esEmailValido(nuevoEmail) {
		return errors.New("email no válido")
	}
	if _, ocupado := g.emailIndex[nuevoEmail]; ocupado {
		return errors.New("email ya en uso")
	}

	delete(g.emailIndex, strings.ToLower(u.email))
	u.email = nuevoEmail
	g.emailIndex[nuevoEmail] = u
	return nil
}

// UsuariosActivos retorna un mapa de todos los usuarios activos.
// Complejidad: O(n)
func (g *GestorDeUsuarios) UsuariosActivos() map[int]*Usuario {
	resultado := make(map[int]*Usuario)
	for id, u := range g.usuarios {
		if u.activo {
			resultado[id] = u
		}
	}
	return resultado
}

// UsuariosActivosPorInteres devuelve una lista de usuarios activos con un interés determinado.
// Complejidad: O(n)
func (g *GestorDeUsuarios) UsuariosActivosPorInteres(interes string) []*Usuario {
	interes = strings.ToLower(strings.TrimSpace(interes))
	var resultado []*Usuario
	for _, u := range g.usuarios {
		if !u.activo {
			continue
		}
		for _, i := range u.intereses {
			if i == interes {
				resultado = append(resultado, u)
				break
			}
		}
	}
	return resultado
}

// Desactivar cambia el estado del usuario a inactivo.
func (g *GestorDeUsuarios) desactivar(id int) error {
	if id <= 0 {
		return errors.New("id incorrecto, debe ser mayor a 0")
	}

	user, existe := g.usuarios[id]

	if !existe {
		return errors.New("el usuario no existe")
	}

	user.activo = false

	return nil
}

// Reactivar cambia el estado del usuario a activo.
func (g *GestorDeUsuarios) reactivar(id int) error {
	if id <= 0 {
		return errors.New("id incorrecto, debe ser mayor a 0")
	}

	user, existe := g.usuarios[id]

	if !existe {
		return errors.New("el usuario no existe")
	}

	user.activo = true

	return nil
}

// Funcion para verificar si una clave ya esta registrada.
func (g *GestorDeUsuarios) claveYaRegistrada(clave string) bool {
	for _, u := range g.usuarios {
		if u.clave == clave {
			return true
		}
	}
	return false
}

// esEmailValido valida el formato del email y sus dominios comunes.
func (g *GestorDeUsuarios) esEmailValido(email string) bool {
	re := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	if !re.MatchString(email) {
		return false
	}
	dominiosValidos := []string{
		"@gmail.com", "@hotmail.com", "@outlook.com",
		"@yahoo.com", "@icloud.com", "@live.com",
	}
	for _, dominio := range dominiosValidos {
		if strings.HasSuffix(email, dominio) {
			return true
		}
	}
	return false
}

// claveValida verifica si una clave cumple con requisitos mínimos de seguridad.
func (g *GestorDeUsuarios) claveValida(clave string) bool {
	if len(clave) < 6 || len(clave) > 10 {
		return false
	}
	tieneMayus := regexp.MustCompile(`[A-Z]`).MatchString(clave)
	tieneNumero := regexp.MustCompile(`[0-9]`).MatchString(clave)
	return tieneMayus && tieneNumero
}

// ObtenerUsuarios retorna el mapa completo de usuarios (activos e inactivos).
func (g *GestorDeUsuarios) ObtenerUsuarios() map[int]*Usuario {
	return g.usuarios
}

// TotalUsuarios retorna la cantidad total de usuarios registrados (activos e inactivos).
func (g *GestorDeUsuarios) TotalUsuarios() int {
	return len(g.usuarios)
}
