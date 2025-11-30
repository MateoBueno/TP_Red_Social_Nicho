package estadisticas

import (
	"testing"
	"trabajo-practico-grupal-las-cuatro-cafeteras/src/principales/comunidades"
	"trabajo-practico-grupal-las-cuatro-cafeteras/src/principales/publicaciones"
	"trabajo-practico-grupal-las-cuatro-cafeteras/src/principales/usuarios"

	"github.com/stretchr/testify/assert"
)

func crearComunidadTest(cantidadPosts int) *comunidades.Comunidad {
	usuarioTest := &usuarios.Usuario{}

	gestor := comunidades.NewGestorComunidades()

	com, _ := comunidades.CrearComunidad(usuarioTest, gestor, "Test", "Descripcion", []string{})

	if com != nil {
		for i := 0; i < cantidadPosts; i++ {
			com.AgregarPublicacion("Titulo", "Contenido", "AutorTest", []string{"Tag"})
		}
	}
	return com
}

func setupEscenarioComunidades() (*comunidades.Comunidad, *comunidades.Comunidad, *comunidades.Comunidad, []*comunidades.Comunidad) {
	c1 := crearComunidadTest(2)
	c2 := crearComunidadTest(10)
	c3 := crearComunidadTest(0)

	lista := []*comunidades.Comunidad{c1, c2, c3}
	return c1, c2, c3, lista
}

func TestPublicacionesPorUsuario(t *testing.T) {

	autor1 := "Momo"
	autor2 := "Geronimo"

	publicaciones.CrearPublicacion("P1", "...", autor1, []string{})
	publicaciones.CrearPublicacion("P2", "...", autor1, []string{})
	publicaciones.CrearPublicacion("P3", "...", autor2, []string{})

	resultado := PublicacionesPorUsuario()

	assert.NotNil(t, resultado)
	assert.GreaterOrEqual(t, resultado[autor1], 2)
	assert.GreaterOrEqual(t, resultado[autor2], 1)
}

func TestPublicacionesPorUsuario_SinPublicaciones(t *testing.T) {

	autorFantasma := "momo"

	resultado := PublicacionesPorUsuario()

	_, existe := resultado[autorFantasma]
	assert.False(t, existe, "El autor no debería tener estadísticas")
}

func TestUsuarioConMasSeguidores(t *testing.T) {

	seguidores := map[string]int{
		"Maestro Splinter":   10,
		"Momo":               500,
		"Geronimo Benavidez": 5,
	}

	topUser, cantidad := UsuarioConMasSeguidores(seguidores)

	assert.Equal(t, "Momo", topUser)
	assert.Equal(t, 500, cantidad)
}

func TestUsuarioConMasSeguidores_UnicoUsuario(t *testing.T) {
	seguidores := map[string]int{"momo": 99}

	topUser, cantidad := UsuarioConMasSeguidores(seguidores)

	assert.Equal(t, "momo", topUser)
	assert.Equal(t, 99, cantidad)
}

func TestUsuarioConMasSeguidores_Empate(t *testing.T) {
	seguidores := map[string]int{
		"Momo":             100,
		"Maestro Splinter": 100,
		"Geronimo":         10,
	}

	topUser, cantidad := UsuarioConMasSeguidores(seguidores)

	assert.Equal(t, 100, cantidad)
	assert.Contains(t, []string{"Momo", "Maestro Splinter"}, topUser)
}

func TestUsuarioConMasSeguidores_MapaVacio(t *testing.T) {
	seguidores := make(map[string]int)

	topUser, cantidad := UsuarioConMasSeguidores(seguidores)

	assert.Empty(t, topUser)
	assert.Equal(t, -1, cantidad)
}

func TestGrupoMasActivo(t *testing.T) {
	_, c2, _, lista := setupEscenarioComunidades()

	assert.NotNil(t, lista)
	assert.NotEmpty(t, lista)

	idGanador, cantidad := GrupoMasActivo(lista)

	assert.Equal(t, 10, cantidad)
	assert.Equal(t, c2.ObtenerIdDeComunidad(), idGanador)
}

func TestGrupoMasActivo_ListaVacia(t *testing.T) {
	lista := []*comunidades.Comunidad{}

	idGanador, cantidad := GrupoMasActivo(lista)

	assert.Equal(t, 0, idGanador)
	assert.Equal(t, -1, cantidad)
}

func TestHistogramaTamanios(t *testing.T) {

	g1 := crearComunidadTest(5)
	g2 := crearComunidadTest(5)
	g3 := crearComunidadTest(3)

	lista := []*comunidades.Comunidad{g1, g2, g3}

	hist := HistogramaTamanios(lista)

	assert.NotNil(t, hist)
	assert.Equal(t, 2, hist[5])
	assert.Equal(t, 1, hist[3])
	assert.Equal(t, 0, hist[100])
}

func TestHistogramaTamanios_TodosCero(t *testing.T) {
	g1 := crearComunidadTest(0)
	g2 := crearComunidadTest(0)

	lista := []*comunidades.Comunidad{g1, g2}

	hist := HistogramaTamanios(lista)

	assert.Equal(t, 2, hist[0])
}
