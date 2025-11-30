package publicaciones

import (
	"errors"
	"strings"
)

type Tags struct {
	Nombre        string
	Publicaciones map[int]bool
}

var indiceTags = make(map[string]*Tags)

// ResetTags limpia el índice de tags. (NUEVA)
func ResetTags() {
	indiceTags = make(map[string]*Tags)
}

func CrearNuevoTag(nombre string) *Tags {
	nombre = strings.ToLower(strings.TrimSpace(nombre))

	if nombre == "" {
		return nil
	}

	if tag, existe := indiceTags[nombre]; existe {
		return tag
	}

	nuevoTag := &Tags{
		Nombre:        nombre,
		Publicaciones: make(map[int]bool),
	}

	indiceTags[nombre] = nuevoTag
	return nuevoTag
}

func AgregarPublicacionATag(nombre string, idPublicacion int) {
	nombre = strings.ToLower(strings.TrimSpace(nombre))
	if nombre == "" {
		return
	}

	tag, existe := indiceTags[nombre]

	if !existe {
		tag = &Tags{
			Nombre:        nombre,
			Publicaciones: make(map[int]bool),
		}
		indiceTags[nombre] = tag
	}

	tag.Publicaciones[idPublicacion] = true
}

func EliminarPublicacionDeTag(nombre string, idPublicacion int) error {
	nombre = strings.ToLower(strings.TrimSpace(nombre))
	tag, existe := indiceTags[nombre]
	if !existe {
		return errors.New("el tag no existe")
	}

	delete(tag.Publicaciones, idPublicacion)

	if len(tag.Publicaciones) == 0 {
		delete(indiceTags, nombre)
	}

	return nil
}

func ObtenerPublicacionesIDsPorTag(nombre string) ([]int, error) {
	nombre = strings.ToLower(strings.TrimSpace(nombre))
	tag, existe := indiceTags[nombre]
	if !existe {
		return nil, errors.New("el tag no existe")
	}

	var ids []int

	for id := range tag.Publicaciones {
		ids = append(ids, id)
	}

	return ids, nil
}

func ListarTags() []string {
	var tags []string
	for nombre := range indiceTags {
		tags = append(tags, nombre)
	}
	return tags
}
