package relaciones

import (
	"fmt"
	"testing"
	"trabajo-practico-grupal-las-cuatro-cafeteras/src/principales/usuarios"

	"github.com/stretchr/testify/assert"
)

func gestorUsers() *usuarios.GestorDeUsuarios {
	return usuarios.NewGestorDeUsuarios()
}

func registrarEjemplos() (*usuarios.Usuario, *usuarios.Usuario) {
	ResetRelaciones()
	gu := gestorUsers()
	alberto, _ := usuarios.Registrar(gu, "Alberto", "alberto@gmail.com", "Machoal1", []string{"Deportes", "Música"})
	rodolfo, _ := usuarios.Registrar(gu, "Rodolfo", "rodolfo@gmail.com", "Ch1quit", []string{"Cine", "Lectura"})
	return alberto, rodolfo
}

func TestSeguirUsuario(t *testing.T) {
	alberto, rodolfo := registrarEjemplos()

	err := SeguirUsuario(alberto, rodolfo)
	assert.NoError(t, err, "No debería haber error al seguir usuario")

	seguidos := ObtenerSeguidos(alberto)
	assert.Contains(t, seguidos, rodolfo.ObtenerID(), "Alberto debería seguir a Rodolfo")

	seguidores := ObtenerSeguidores(rodolfo)
	assert.Contains(t, seguidores, alberto.ObtenerID(), "Rodolfo debería tener a Alberto como seguidor")
}

func TestObtenerSeguidores(t *testing.T) {
	alberto, rodolfo := registrarEjemplos()

	SeguirUsuario(alberto, rodolfo)

	seguidores := ObtenerSeguidores(rodolfo)

	assert.Len(t, seguidores, 1, "Rodolfo debería tener 1 seguidor")
	assert.Contains(t, seguidores, alberto.ObtenerID(), "El seguidor debería ser Alberto")
	assert.Equal(t, 1, CantidadSeguidores(rodolfo), "La cantidad de seguidores debería ser 1")
}

func TestObtenerSgdDeLoboSolitario(t *testing.T) {
	_, rodolfo := registrarEjemplos()

	seguidos := ObtenerSeguidos(rodolfo)

	assert.Empty(t, seguidos, "Rodolfo no debería seguir a nadie inicialmente")
	assert.Equal(t, 0, CantidadSeguidos(rodolfo), "La cantidad de seguidos debería ser 0")
}

func TestObtenerSeguidos(t *testing.T) {
	alberto, rodolfo := registrarEjemplos()

	SeguirUsuario(alberto, rodolfo)

	seguidos := ObtenerSeguidos(alberto)

	assert.Len(t, seguidos, 1, "Alberto debería seguir a 1 usuario")
	fmt.Println(seguidos)
	assert.Contains(t, seguidos, rodolfo.ObtenerID(), "Alberto debería seguir a Rodolfo")
	assert.Equal(t, 1, CantidadSeguidos(alberto), "La cantidad de seguidos debería ser 1")
}

func TestAmigosMutuos(t *testing.T) {
	alberto, rodolfo := registrarEjemplos()

	SeguirUsuario(alberto, rodolfo)

	SeguirUsuario(rodolfo, alberto)

	amigosAlberto := ObtenerAmigosMutuos(alberto)

	amigosRodolfo := ObtenerAmigosMutuos(rodolfo)

	assert.Len(t, amigosAlberto, 1, "Alberto debería tener 1 amigo mutuo")
	assert.Contains(t, amigosAlberto, rodolfo.ObtenerID(), "Alberto debería tener a Rodolfo como amigo mutuo")

	assert.Len(t, amigosRodolfo, 1, "Rodolfo debería tener 1 amigo mutuo")
	assert.Contains(t, amigosRodolfo, alberto.ObtenerID(), "Rodolfo debería tener a Alberto como amigo mutuo")
}

func TestAmigosMutuosSinMutualidad(t *testing.T) {
	alberto, rodolfo := registrarEjemplos()

	SeguirUsuario(alberto, rodolfo)

	amigosAlberto := ObtenerAmigosMutuos(alberto)
	amigosRodolfo := ObtenerAmigosMutuos(rodolfo)

	assert.Empty(t, amigosAlberto, "Alberto no debería tener amigos mutuos si Rodolfo no lo sigue")
	assert.Empty(t, amigosRodolfo, "Rodolfo no debería tener amigos mutuos si no sigue a Alberto")
}

func TestDejarDeSeguir(t *testing.T) {
	alberto, rodolfo := registrarEjemplos()

	SeguirUsuario(alberto, rodolfo)

	seguidosInicial := ObtenerSeguidos(alberto)
	assert.Len(t, seguidosInicial, 1, "Debería seguir inicialmente a 1 usuario")

	err := DejarDeSeguir(alberto, rodolfo)

	assert.NoError(t, err, "No debería haber error al dejar de seguir")

	seguidosFinal := ObtenerSeguidos(alberto)
	assert.Empty(t, seguidosFinal, "No debería seguir a nadie después de dejar de seguir")

	seguidoresFinal := ObtenerSeguidores(rodolfo)
	assert.Empty(t, seguidoresFinal, "Rodolfo no debería tener seguidores después de que Alberto deje de seguirlo")
}

func TestDejarDeSeguirInexistente(t *testing.T) {
	alberto, rodolfo := registrarEjemplos()

	err := DejarDeSeguir(alberto, rodolfo)

	assert.NoError(t, err, "No debería haber error al dejar de seguir una relación inexistente")
}

func TestNoSeguirseASiMismo(t *testing.T) {
	alberto, _ := registrarEjemplos()

	err := SeguirUsuario(alberto, alberto)

	assert.Error(t, err, "Debería haber error al intentar seguirse a sí mismo")
	assert.Contains(t, err.Error(), "un usuario no se puede seguir a si mismo", "El error debería indicar que no puede seguirse a sí mismo")
}

func TestRelacionDuplicada(t *testing.T) {
	alberto, rodolfo := registrarEjemplos()

	err1 := SeguirUsuario(alberto, rodolfo)
	assert.NoError(t, err1)

	err2 := SeguirUsuario(alberto, rodolfo)
	assert.NoError(t, err2, "No debería haber error al intentar seguir duplicado")

	seguidos := ObtenerSeguidos(alberto)
	assert.Len(t, seguidos, 1, "Solo debería haber una relación única")
}

func TestCantidadesConsistentes(t *testing.T) {
	alberto, rodolfo := registrarEjemplos()

	assert.Equal(t, 0, CantidadSeguidores(alberto), "Cantidad inicial de seguidores debería ser 0")
	assert.Equal(t, 0, CantidadSeguidos(alberto), "Cantidad inicial de seguidos debería ser 0")

	SeguirUsuario(alberto, rodolfo)

	assert.Equal(t, 1, CantidadSeguidos(alberto), "Alberto debería seguir a 1 usuario")
	assert.Equal(t, 1, CantidadSeguidores(rodolfo), "Rodolfo debería tener 1 seguidor")

	DejarDeSeguir(alberto, rodolfo)

	assert.Equal(t, 0, CantidadSeguidos(alberto), "Alberto no debería seguir a nadie")
	assert.Equal(t, 0, CantidadSeguidores(rodolfo), "Rodolfo no debería tener seguidores")
}
