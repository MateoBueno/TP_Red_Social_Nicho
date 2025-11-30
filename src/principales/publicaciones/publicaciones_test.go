package publicaciones

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func resetearEntorno() {
	publicaciones = nil
	indiceTags = make(map[string]*Tags)
	contadorID = 1
}

func setupConPublicacion(t *testing.T) *Publicacion {
	resetearEntorno()
	pub, err := CrearPublicacion("Titulo Base", "Contenido Base", "AutorBase", []string{"Momo", "Test"})
	assert.NoError(t, err)
	return pub
}

func TestCrearPublicacion(t *testing.T) {
	resetearEntorno()

	pub, err := CrearPublicacion("Mis cuatro cafeteras", "yo tengo cuatro cafeteras", "Momo", []string{"WWII", "Platense"})

	assert.NoError(t, err)
	assert.NotNil(t, pub)

	assert.Equal(t, 1, pub.ID)
	assert.Equal(t, "Mis cuatro cafeteras", pub.Titulo)
	assert.Equal(t, "Momo", pub.Autor)

	assert.Len(t, pub.Tags, 2)
	assert.Equal(t, []string{"wwii", "platense"}, pub.Tags)

	assert.Len(t, indiceTags, 2)
}

func TestCrearPublicacionSinTags(t *testing.T) {
	resetearEntorno()

	pub, err := CrearPublicacion("Solo Texto", "Sin tags aqui", "Momo", []string{})

	assert.NoError(t, err)
	assert.NotNil(t, pub)
	assert.Empty(t, pub.Tags)
	assert.Equal(t, 1, pub.ID)
}

func TestObtenerPublicacionPorID(t *testing.T) {
	pubInicial := setupConPublicacion(t)

	obtenida, err := ObtenerPublicacionPorID(pubInicial.ID)

	assert.NoError(t, err)
	assert.NotNil(t, obtenida)
	assert.Equal(t, pubInicial.Titulo, obtenida.Titulo)
	assert.Equal(t, pubInicial.ID, obtenida.ID)
}

func TestObtenerPublicacionPorIDInexistente(t *testing.T) {
	resetearEntorno()

	_, err := ObtenerPublicacionPorID(999)

	assert.Error(t, err, "Debería retornar error al buscar un ID que no existe")
}

func TestActualizarPublicacion(t *testing.T) {
	pub := setupConPublicacion(t)

	actualizada, err := ActualizarPublicacion(pub.ID, "Mis cuatro cafeteras", "momo el mejor", []string{"wwii", "platense", "fantasmear"})

	assert.NoError(t, err)
	assert.NotNil(t, actualizada)

	assert.Equal(t, "Mis cuatro cafeteras", actualizada.Titulo)
	assert.Equal(t, "momo el mejor", actualizada.Contenido)
	assert.Len(t, actualizada.Tags, 3)
	assert.Equal(t, []string{"wwii", "platense", "fantasmear"}, actualizada.Tags)

	if tagsObj, existe := indiceTags["test"]; existe {
		_, estaEnIndice := tagsObj.Publicaciones[pub.ID]
		assert.False(t, estaEnIndice)
	}
}

func TestActualizarPublicacionInexistente(t *testing.T) {
	resetearEntorno()

	_, err := ActualizarPublicacion(999, "Momo", "...", []string{"Tag"})

	assert.Error(t, err, "Debería retornar error al actualizar un ID inexistente")
}

func TestEliminarPublicacion(t *testing.T) {
	pub := setupConPublicacion(t)

	err := EliminarPublicacion(pub.ID)

	assert.NoError(t, err)

	assert.Empty(t, publicaciones)

	if _, existe := indiceTags["wwii"]; existe {
		assert.Empty(t, indiceTags["wwii"].Publicaciones)
	}
}

func TestEliminarPublicacionInexistente(t *testing.T) {
	resetearEntorno()

	err := EliminarPublicacion(999)

	assert.Error(t, err, "Debería retornar error al eliminar un ID inexistente")
}

func TestObtenerPublicacionesPorTag(t *testing.T) {
	resetearEntorno()

	pub1, _ := CrearPublicacion("Mis cuatro cafeteras", "juanceto01 vas a ser el primer baneado", "Momo", []string{"wwii"})
	pub2, _ := CrearPublicacion("Mis tres propiedades", "Saca la bandera que la representas mal", "MomoOOC", []string{"wwii", "platense"})

	pubs, err := ObtenerPublicacionesPorTag("WWII")

	assert.NoError(t, err)
	assert.Len(t, pubs, 2)

	idsEncontrados := []int{pubs[0].ID, pubs[1].ID}

	assert.Contains(t, idsEncontrados, pub1.ID)
	assert.Contains(t, idsEncontrados, pub2.ID)
}

func TestObtenerPublicacionesPorTagSinResultados(t *testing.T) {
	resetearEntorno()
	CrearPublicacion("Momo post", "...", "Fantasma", []string{"Java"})

	pubs, err := ObtenerPublicacionesPorTag("Cafetera")

	assert.Error(t, err)
	assert.EqualError(t, err, "el tag no existe")
	assert.Empty(t, pubs, "La lista debería estar vacía")
}

func TestTagsMayus(t *testing.T) {
	resetearEntorno()

	pub, _ := CrearPublicacion("Mis cuatro cafeteras", "...", "Momo", []string{"wwii"})

	pubs1, _ := ObtenerPublicacionesPorTag("wwii")
	pubs2, _ := ObtenerPublicacionesPorTag("WWII")

	assert.Len(t, pubs1, 1)
	assert.Len(t, pubs2, 1)
	assert.Equal(t, pub.ID, pubs1[0].ID)
}
