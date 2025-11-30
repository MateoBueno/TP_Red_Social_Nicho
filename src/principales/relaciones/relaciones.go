package relaciones

import (
	"errors"
	"time"

	"trabajo-practico-grupal-las-cuatro-cafeteras/src/principales/usuarios"
)

type Relacion struct {
	seguidor *usuarios.Usuario
	seguido  *usuarios.Usuario
	fecha    string
}

var relaciones = make(map[int]map[int]*Relacion)

func ResetRelaciones() {
	relaciones = make(map[int]map[int]*Relacion)
}

// NuevaRelacion crea y devuelve una instancia de Relacion con la fecha actual.
func NuevaRelacion(seguidor, seguido *usuarios.Usuario) *Relacion {
	return &Relacion{
		seguidor: seguidor,
		seguido:  seguido,
		fecha:    time.Now().Format("02-01-2006"),
	}
}

// Verifica que los usuarios existan y que no se sigan a sí mismos.
// Si ya lo sigue, no hacer nada.
func SeguirUsuario(seguidor, seguido *usuarios.Usuario) error {
	if seguidor == nil || seguido == nil {
		return errors.New("el usuario no existe, no puede ser nulo")
	}
	if seguidor.ObtenerID() == seguido.ObtenerID() {
		return errors.New("un usuario no se puede seguir a si mismo")
	}

	// asegurar que exista el mapa interno
	if relaciones[seguidor.ObtenerID()] == nil {
		relaciones[seguidor.ObtenerID()] = make(map[int]*Relacion)
	}

	// si ya existe, idempotente -> no error
	if relaciones[seguidor.ObtenerID()][seguido.ObtenerID()] != nil {
		return nil
	}

	relaciones[seguidor.ObtenerID()][seguido.ObtenerID()] = NuevaRelacion(seguidor, seguido)
	return nil
}

// Elimina la relación si existe.
// Es idempotente: no devuelve error si no existía.
func DejarDeSeguir(seguidor, seguido *usuarios.Usuario) error {
	if seguidor == nil || seguido == nil {
		return errors.New("los usuarios no existen, no pueden ser nulos")
	}

	if relaciones[seguidor.ObtenerID()] == nil || relaciones[seguidor.ObtenerID()][seguido.ObtenerID()] == nil {
		// idempotente: no es error si no existía
		return nil
	}

	delete(relaciones[seguidor.ObtenerID()], seguido.ObtenerID())
	// si el mapa interno queda vacío, podés eliminar la entrada externa opcionalmente
	if len(relaciones[seguidor.ObtenerID()]) == 0 {
		delete(relaciones, seguidor.ObtenerID())
	}

	return nil
}

// Devuelve todos los IDs que el usuario sigue.
func ObtenerSeguidos(usuario *usuarios.Usuario) []int {
	if usuario == nil || relaciones[usuario.ObtenerID()] == nil {
		return []int{}
	}
	var seguidos []int
	for seguidoID := range relaciones[usuario.ObtenerID()] {
		seguidos = append(seguidos, seguidoID)
	}
	return seguidos
}

// Recorre el mapa y devuelve todos los que lo siguen.
func ObtenerSeguidores(usuario *usuarios.Usuario) []int {
	if usuario == nil {
		return []int{}
	}

	var seguidores []int
	for seguidorID, mapaSeguidos := range relaciones {
		if mapaSeguidos[usuario.ObtenerID()] != nil {
			seguidores = append(seguidores, seguidorID)
		}
	}
	return seguidores
}

// Devuelve los IDs de usuarios que él sigue y que también lo siguen a él.
func ObtenerAmigosMutuos(usuario *usuarios.Usuario) []int {
	if usuario == nil {
		return []int{}
	}

	seguidores := ObtenerSeguidores(usuario)
	seguidos := ObtenerSeguidos(usuario)

	seguidoresMap := make(map[int]bool)
	for _, seguidorID := range seguidores {
		seguidoresMap[seguidorID] = true
	}

	var amigos []int
	for _, seguidoID := range seguidos {
		if seguidoresMap[seguidoID] {
			amigos = append(amigos, seguidoID)
		}
	}
	return amigos
}

// Retorna la cantidad de seguidores
func CantidadSeguidores(usuario *usuarios.Usuario) int {
	return len(ObtenerSeguidores(usuario))
}

// Retorna la cantidad de seguidos
func CantidadSeguidos(usuario *usuarios.Usuario) int {
	return len(ObtenerSeguidos(usuario))
}

func DesdeCuandoSigue(seguidor, seguido *usuarios.Usuario) (string, error) {
	if seguidor == nil || seguido == nil {
		return "", errors.New("el usuario no existe, no puede ser nulo")
	}
	if relaciones[seguidor.ObtenerID()] == nil || relaciones[seguidor.ObtenerID()][seguido.ObtenerID()] == nil {
		return "", errors.New("no existe la relación")
	}
	return relaciones[seguidor.ObtenerID()][seguido.ObtenerID()].fecha, nil
}

// ObtenerConteoSeguidoresPorID retorna un mapa con el ID de usuario como clave y la cantidad de seguidores como valor. (NUEVA)
func ObtenerConteoSeguidoresPorID(gu *usuarios.GestorDeUsuarios) map[int]int {
	conteo := make(map[int]int)

	// Iteramos sobre todos los usuarios (activos e inactivos)
	for id, u := range gu.ObtenerUsuarios() {
		conteo[id] = CantidadSeguidores(u)
	}

	return conteo
}

// ObtenerTotalRelaciones calcula el número total de relaciones de seguimiento en el sistema.
func ObtenerTotalRelaciones() int {
	total := 0
	for _, mapaSeguidos := range relaciones {
		total += len(mapaSeguidos)
	}
	return total
}

// ObtenerMaxSeguidores encuentra el usuario con la mayor cantidad de seguidores.
// Requiere acceso al GestorDeUsuarios para iterar sobre todos los usuarios.
func ObtenerMaxSeguidores(g *usuarios.GestorDeUsuarios) (*usuarios.Usuario, int) {
	maxSeguidores := -1
	var usuarioMaxSeguidores *usuarios.Usuario

	for _, u := range g.ObtenerUsuarios() {
		cantidad := CantidadSeguidores(u)
		if cantidad > maxSeguidores {
			maxSeguidores = cantidad
			usuarioMaxSeguidores = u
		}
	}

	return usuarioMaxSeguidores, maxSeguidores
}
