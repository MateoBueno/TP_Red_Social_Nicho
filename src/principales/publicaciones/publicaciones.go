package publicaciones

import (
	"errors"
	"sort"
	"strings"
	"time"
)

type Publicacion struct {
	ID        int
	Titulo    string
	Contenido string
	Autor     string
	Tags      []string
	Fecha     time.Time
}

// Estructura auxiliar para el ranking de tags
type TagRank struct {
	Tag   string
	Count int
}

var publicaciones []*Publicacion
var contadorID int = 1

// ResetPublicaciones limpia todas las publicaciones y reinicia el contador de ID. (NUEVA)
func ResetPublicaciones() {
	publicaciones = nil
	contadorID = 1
	ResetTags()
}

func CrearPublicacion(titulo, contenido, autor string, tags []string) (*Publicacion, error) {
	if titulo == "" || contenido == "" || autor == "" {
		return &Publicacion{}, errors.New("faltan campos obligatorios")

	}

	normalizados := normalizarTags(tags)

	publicacion := &Publicacion{
		ID:        contadorID,
		Titulo:    titulo,
		Contenido: contenido,
		Autor:     autor,
		Tags:      normalizados,
		Fecha:     time.Now(),
	}

	publicaciones = append(publicaciones, publicacion)

	for _, tag := range normalizados {
		AgregarPublicacionATag(tag, publicacion.ID)
	}

	contadorID++
	return publicacion, nil
}

func ObtenerPublicacionPorID(id int) (*Publicacion, error) {
	for _, p := range publicaciones {
		if p.ID == id {
			return p, nil
		}
	}
	return nil, errors.New("no se encontró la publicación")
}

func ActualizarPublicacion(id int, nuevoTitulo, nuevoContenido string, nuevosTags []string) (*Publicacion, error) {
	if nuevoTitulo == "" || nuevoContenido == "" {
		return nil, errors.New("el título y contenido no pueden estar vacíos")
	}

	for i, p := range publicaciones {
		if p.ID == id {
			for _, tag := range p.Tags {
				EliminarPublicacionDeTag(strings.ToLower(tag), p.ID)
			}

			normalizados := normalizarTags(nuevosTags)

			publicaciones[i].Titulo = nuevoTitulo
			publicaciones[i].Contenido = nuevoContenido
			publicaciones[i].Tags = normalizados

			for _, tag := range normalizados {
				AgregarPublicacionATag(tag, p.ID)
			}

			return publicaciones[i], nil
		}
	}

	return nil, errors.New("no se encontró la publicación")
}

func EliminarPublicacion(id int) error {
	for i, p := range publicaciones {
		if p.ID == id {
			for _, tag := range p.Tags {
				EliminarPublicacionDeTag(strings.ToLower(tag), id)
			}

			publicaciones = append(publicaciones[:i], publicaciones[i+1:]...)
			return nil
		}
	}
	return errors.New("no se encontró la publicación")
}

func ObtenerPublicacionesPorTag(nombre string) ([]*Publicacion, error) {
	ids, err := ObtenerPublicacionesIDsPorTag(strings.ToLower(nombre))
	if err != nil {
		return nil, err
	}

	var resultado []*Publicacion
	for _, id := range ids {
		if pub, err := ObtenerPublicacionPorID(id); err == nil {
			resultado = append(resultado, pub)
		}
	}

	if len(resultado) == 0 {
		return nil, errors.New("no hay publicaciones con este tag")
	}

	return resultado, nil
}

func ListarPublicaciones() []*Publicacion {
	copia := make([]*Publicacion, len(publicaciones))
	copy(copia, publicaciones)
	return copia
}

func normalizarTags(tags []string) []string {
	vistos := make(map[string]bool)
	var resultado []string
	for _, tag := range tags {
		t := strings.ToLower(strings.TrimSpace(tag))
		if t != "" && !vistos[t] {
			vistos[t] = true
			resultado = append(resultado, t)
		}
	}
	return resultado
}

// ObtenerConteoPublicacionesPorAutor devuelve un mapa con la cantidad de publicaciones por nombre de autor.
func ObtenerConteoPublicacionesPorAutor() map[string]int {
	conteo := make(map[string]int)
	for _, p := range publicaciones {
		conteo[p.Autor]++
	}
	return conteo
}

// TagsMasPopulares devuelve una lista de los tags más populares ordenados por número de publicaciones.
func TagsMasPopulares(topN int) []TagRank {
	var ranking []TagRank
	for nombre, tag := range indiceTags {
		ranking = append(ranking, TagRank{
			Tag:   nombre,
			Count: len(tag.Publicaciones),
		})
	}

	// Simple sorting: ordenar de forma descendente por Count
	sort.Slice(ranking, func(i, j int) bool {
		return ranking[i].Count > ranking[j].Count
	})

	if topN > 0 && len(ranking) > topN {
		return ranking[:topN]
	}
	return ranking
}

// ObtenerPublicacionesPorAutores devuelve todas las publicaciones hechas por una lista de nombres de autores.
func ObtenerPublicacionesPorAutores(nombresAutores map[string]bool) []*Publicacion {
	if len(nombresAutores) == 0 {
		return []*Publicacion{}
	}

	var resultado []*Publicacion
	for _, p := range publicaciones {
		if nombresAutores[p.Autor] {
			resultado = append(resultado, p)
		}
	}
	return resultado
}
