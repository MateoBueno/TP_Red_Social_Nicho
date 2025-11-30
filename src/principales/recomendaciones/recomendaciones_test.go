package recomendaciones

import (
	"testing"
	"trabajo-practico-grupal-las-cuatro-cafeteras/src/principales/comunidades"
	"trabajo-practico-grupal-las-cuatro-cafeteras/src/principales/relaciones"
	"trabajo-practico-grupal-las-cuatro-cafeteras/src/principales/usuarios"

	"github.com/stretchr/testify/assert"
)

func registrarEjemplos() (*usuarios.Usuario, *usuarios.Usuario, *comunidades.Comunidad, *usuarios.GestorDeUsuarios, *comunidades.GestorComunidades) {
	relaciones.ResetRelaciones()
	gu := usuarios.NewGestorDeUsuarios()
	gc := comunidades.NewGestorComunidades()

	alberto, _ := usuarios.Registrar(gu, "Alberto", "alberto@gmail.com", "Machoal1", []string{"Deportes", "Música", "Tecnología", "Cine", "GameOfThrones"})

	rodolfo, _ := usuarios.Registrar(gu, "Rodolfo", "rodolfo@gmail.com", "Ch1quit", []string{"Cine", "Lectura", "Tecnología", "Música"})

	grupoTech, _ := comunidades.CrearComunidad(alberto, gc, "Tech Lovers", "Grupo de tecnología", []string{"Tecnología"})

	return alberto, rodolfo, grupoTech, gu, gc
}

func TestRecomendarUsuarios_AmigosDeAmigos(t *testing.T) {

	alberto, rodolfo, _, gu, _ := registrarEjemplos()

	carlos, _ := usuarios.Registrar(gu, "Carlos", "carlos@gmail.com", "Pass123", []string{"Deportes", "Arte"})

	relaciones.SeguirUsuario(alberto, rodolfo)
	relaciones.SeguirUsuario(rodolfo, alberto)

	relaciones.SeguirUsuario(rodolfo, carlos)
	relaciones.SeguirUsuario(carlos, rodolfo)

	recomendaciones := RecomendarUsuarios(alberto, gu, 5)

	foundCarlos := false
	for _, rec := range recomendaciones {
		if rec.usuario.ObtenerID() == carlos.ObtenerID() {
			foundCarlos = true
			assert.Contains(t, rec.razon, "Rodolfo", "La razón debería mencionar a Rodolfo")
			assert.Greater(t, rec.puntuacion, 0.0, "Debería tener puntuación positiva")
			break
		}
	}
	assert.True(t, foundCarlos, "Debería recomendar a Carlos por ser amigo de Rodolfo")
}

func TestRecomendarUsuarios_InteresesSimilares(t *testing.T) {
	alberto, rodolfo, _, gu, _ := registrarEjemplos()

	recomendaciones := RecomendarUsuarios(alberto, gu, 5)

	foundRodolfo := false
	for _, rec := range recomendaciones {
		if rec.usuario.ObtenerID() == rodolfo.ObtenerID() {
			foundRodolfo = true
			assert.Contains(t, rec.razon, "Intereses", "La razón debería mencionar intereses similares")
			assert.Greater(t, rec.puntuacion, 0.0, "Debería tener puntuación positiva")
			break
		}
	}
	assert.True(t, foundRodolfo, "Debería recomendar a Rodolfo por intereses similares")
}

func TestRecomendarUsuarios_NoRecomendarAmigos(t *testing.T) {
	alberto, rodolfo, _, gu, _ := registrarEjemplos()

	relaciones.SeguirUsuario(alberto, rodolfo)
	relaciones.SeguirUsuario(rodolfo, alberto)

	recomendaciones := RecomendarUsuarios(alberto, gu, 5)

	for _, rec := range recomendaciones {
		assert.NotEqual(t, rec.usuario.ObtenerID(), rodolfo.ObtenerID(),
			"No debería recomendar a Rodolfo porque ya son amigos")
	}
}

func TestRecomendarUsuarios_NoRecomendarASiMismo(t *testing.T) {
	alberto, _, _, gu, _ := registrarEjemplos()

	recomendaciones := RecomendarUsuarios(alberto, gu, 5)

	for _, rec := range recomendaciones {
		assert.NotEqual(t, rec.usuario.ObtenerID(), alberto.ObtenerID(),
			"No debería recomendarse a sí mismo")
	}
}

func TestRecomendarGrupos_InteresesSimilares(t *testing.T) {
	alberto, rodolfo, _, _, gc := registrarEjemplos()
	grupoCine, _ := comunidades.CrearComunidad(rodolfo, gc, "Cine Club", "Grupo de cine y música", []string{"Cine", "Música", "GameOfThrones"})
	recomendaciones := RecomendarGrupos(alberto, gc, 5)

	todos := gc.ObtenerTodasComunidades()
	assert.Equal(t, 2, len(todos), "Debería haber 2 grupos registrados en el gestor")

	foundCineClub := false

	for _, rec := range recomendaciones {
		if rec.grupo.ObtenerIdDeComunidad() == grupoCine.ObtenerIdDeComunidad() {
			foundCineClub = true
			assert.Contains(t, rec.razon, "interes", "La razón debería mencionar intereses")
			assert.Greater(t, rec.puntuacion, 0.0, "Debería tener puntuación positiva")
			break
		}
	}

	assert.True(t, foundCineClub, "Debería recomendar el grupo Cine Club por intereses similares")
}

func TestRecomendarGrupos_NoRecomendarGruposDelUsuario(t *testing.T) {
	alberto, _, grupoTech, _, gc := registrarEjemplos()

	recomendaciones := RecomendarGrupos(alberto, gc, 5)

	for _, rec := range recomendaciones {
		assert.NotEqual(t, rec.grupo.ObtenerIdDeComunidad(), grupoTech.ObtenerIdDeComunidad(),
			"No debería recomendar grupoTech porque ya está en él")
	}
}

func TestRecomendarUsuarios_Limite(t *testing.T) {
	alberto, _, _, gu, _ := registrarEjemplos()

	for i := 0; i < 10; i++ {
		usuarios.Registrar(gu,
			"Usuario"+string(rune(65+i)),
			"user"+string(rune(65+i))+"@test.com",
			"Pass123",
			[]string{"Tecnología"})
	}

	recomendaciones := RecomendarUsuarios(alberto, gu, 3)

	assert.LessOrEqual(t, len(recomendaciones), 3, "No debería exceder el límite de 3 recomendaciones")
}

func TestRecomendarGrupos_Limite(t *testing.T) {
	alberto, _, _, _, gc := registrarEjemplos()

	for i := 0; i < 10; i++ {
		comunidades.CrearComunidad(alberto, gc,
			"Grupo"+string(rune(65+i)),
			"Grupo de tecnología",
			[]string{"Tecnología"})
	}

	recomendaciones := RecomendarGrupos(alberto, gc, 3)

	assert.LessOrEqual(t, len(recomendaciones), 3, "No debería exceder el límite de 3 recomendaciones")
}

func TestCalcularSimilitudIntereses(t *testing.T) {
	intereses1 := []string{"Deportes", "Música", "Cine"}
	intereses2 := []string{"Música", "Cine", "Arte"}
	intereses3 := []string{"Literatura", "Pintura"}

	similitud1 := calcularSimilitudIntereses(intereses1, intereses2)
	similitud2 := calcularSimilitudIntereses(intereses1, intereses3)

	assert.InDelta(t, 0.5, similitud1, 0.01, "Similitud debería ser 0.5")
	assert.InDelta(t, 0.0, similitud2, 0.01, "Similitud debería ser 0.0")
}

func TestObtenerInteresesComunes(t *testing.T) {
	intereses1 := []string{"Deportes", "Música", "Cine"}
	intereses2 := []string{"Música", "Cine", "Arte"}
	intereses3 := []string{"Literatura", "Pintura"}

	comunes1 := obtenerInteresesComunes(intereses1, intereses2)
	comunes2 := obtenerInteresesComunes(intereses1, intereses3)

	assert.ElementsMatch(t, []string{"Música", "Cine"}, comunes1, "Debería encontrar Música y Cine como comunes")
	assert.Empty(t, comunes2, "No debería haber intereses comunes")
}

func TestEliminarDuplicadosYOrdenar(t *testing.T) {
	alberto, rodolfo, _, _, _ := registrarEjemplos()

	recomendaciones := []RecomendacionUsuario{
		{usuario: rodolfo, puntuacion: 0.8, razon: "Razón 1"},
		{usuario: rodolfo, puntuacion: 1.2, razon: "Razón 2"},
		{usuario: alberto, puntuacion: 0.5, razon: "Razón 3"},
	}

	resultado := eliminarDuplicadosYOrdenarUsuarios(recomendaciones)

	assert.Len(t, resultado, 2, "Debería eliminar duplicados")
	assert.Equal(t, 1.2, resultado[0].puntuacion, "Debería mantener la mayor puntuación")
	assert.Equal(t, rodolfo.ObtenerID(), resultado[0].usuario.ObtenerID(), "Rodolfo debería estar primero por tener mayor puntuación")
}
