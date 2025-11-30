package comunidades

import (
	"fmt"
	"testing"
	"trabajo-practico-grupal-las-cuatro-cafeteras/src/principales/usuarios"

	"github.com/stretchr/testify/assert"
)

func gestorUsers() *usuarios.GestorDeUsuarios {
	return usuarios.NewGestorDeUsuarios()
}

func setupUsers() (*usuarios.GestorDeUsuarios, *usuarios.Usuario, *usuarios.Usuario, *usuarios.Usuario) {
	gu := gestorUsers()
	alberto, _ := usuarios.Registrar(gu, "Alberto", "alberto@gmail.com", "Machoal1", []string{"Deportes", "Música"})
	rodolfo, _ := usuarios.Registrar(gu, "Rodolfo", "rodolfo@gmail.com", "Ch1quit", []string{"Cine", "Lectura"})
	miguel, _ := usuarios.Registrar(gu, "Miguel", "miguelito@yahoo.com", "Bokita12", []string{"Programación", "Libros", "Plantas"})

	return gu, alberto, rodolfo, miguel
}

func setupGestor() *GestorComunidades {
	return NewGestorComunidades()
}

func TestNewGestorComunidad(t *testing.T) {
	gc := setupGestor()
	assert.NotNil(t, gc)
	assert.NotNil(t, gc.Comunidades)
	assert.NotNil(t, gc.Proximo_ID)
}

func setupComunidades(u1 *usuarios.Usuario, u2 *usuarios.Usuario, u3 *usuarios.Usuario) (*GestorComunidades, *Comunidad, *Comunidad, *Comunidad) {
	gc := setupGestor()
	c1, _ := CrearComunidad(u1, gc, "GrupoDeAlbertito", "hola soy alberto unanse a mi grupo", []string{"Programacion", "Videojuegos"})
	c2, _ := CrearComunidad(u2, gc, "RodolfoMasterLider69", "solo los betas se unen", []string{"Programacion", "Mitologia", "Politica", "Videojuegos"})
	c3, _ := CrearComunidad(u3, gc, "MiguelitoMandaElGrupo", "hola chicos este es un grupo religioso", []string{"Religión", "La Cruz", "VideoJuegos", "Mitologia", "Programacion"})

	return gc, c1, c2, c3
}

//Test de Comunidades

func TestCrearComunidadUnMiembro(t *testing.T) {
	_, alb, rod, mig := setupUsers()
	gc, c1, _, _ := setupComunidades(alb, rod, mig)
	assert.NotNil(t, c1)
	assert.NotNil(t, c1.intereses)
	assert.NotNil(t, c1.nombre_comunidad)
	assert.NotNil(t, c1.id_comunidad)
	assert.NotNil(t, c1.miembros_comunidad)
	assert.NotNil(t, c1.admins_comunidad)
	assert.NotNil(t, c1.publicaciones_comunidad)

	assert.Equal(t, 3, len(gc.Comunidades))

	assert.True(t, c1.publicaciones_comunidad.IsEmpty())
	assert.Equal(t, 1, c1.id_comunidad)
	assert.Equal(t, 1, c1.miembros_comunidad.Size())
	assert.Equal(t, 1, c1.admins_comunidad.Size())
}

func TestAgregarMiembro(t *testing.T) {
	_, alb, rod, mig := setupUsers()
	_, c1, _, _ := setupComunidades(alb, rod, mig)

	assert.Equal(t, 1, c1.miembros_comunidad.Size())
	assert.Equal(t, 1, c1.admins_comunidad.Size())

	err1 := c1.AgregarMiembro(mig)
	assert.NoError(t, err1)

	assert.Equal(t, 2, c1.miembros_comunidad.Size())
	assert.Equal(t, 1, c1.admins_comunidad.Size())

	err2 := c1.AgregarMiembro(rod)
	assert.NoError(t, err2)

	assert.Equal(t, 3, c1.miembros_comunidad.Size())
	assert.Equal(t, 1, c1.admins_comunidad.Size())
}

func TestEsMiembro(t *testing.T) {
	_, alb, rod, mig := setupUsers()
	_, c1, _, _ := setupComunidades(alb, rod, mig)

	c1.AgregarMiembro(rod)
	c1.AgregarMiembro(mig)

	assert.True(t, c1.EsMiembro(mig))
	assert.True(t, c1.EsMiembro(rod))
}

func TestNoEsMiembro(t *testing.T) {
	_, alb, rod, mig := setupUsers()
	_, c1, _, _ := setupComunidades(alb, rod, mig)

	assert.False(t, c1.EsMiembro(mig))
	assert.False(t, c1.EsMiembro(rod))
}

func TestObtenerMiembros(t *testing.T) {
	gu, alb, rod, mig := setupUsers()
	_, c1, _, _ := setupComunidades(alb, rod, mig)

	c1.AgregarMiembro(rod)
	c1.AgregarMiembro(mig)

	miembros := []*usuarios.Usuario{alb, rod, mig}
	users, _ := c1.ObtenerMiembrosDeComunidad(gu)

	assert.ElementsMatch(t, users, miembros)
}

func TestAgregarPublicacion(t *testing.T) {
	_, alb, rod, mig := setupUsers()
	_, c1, _, _ := setupComunidades(alb, rod, mig)

	c1.AgregarPublicacion("Boca-Riber", "Este domingo se juega el superclasico!!!", alb.ObtenerNombre(), []string{"#VasACorrerGallina"})

	assert.False(t, c1.publicaciones_comunidad.IsEmpty())
	assert.Equal(t, 1, len(c1.publicaciones_comunidad.ToSlice()))
}

func TestObtenerFeed(t *testing.T) {
	_, alb, rod, mig := setupUsers()
	_, c1, _, _ := setupComunidades(alb, rod, mig)

	c1.AgregarPublicacion("Boca-Riber", "Este domingo se juega el superclasico!!!", alb.ObtenerNombre(), []string{"#VasACorrerGallina"})

	assert.False(t, c1.publicaciones_comunidad.IsEmpty())
	assert.Equal(t, 1, len(c1.ObtenerFeedDeLaComunidad()))
}

func TestAgregarIntereses(t *testing.T) {
	_, alb, rod, mig := setupUsers()
	_, c1, _, _ := setupComunidades(alb, rod, mig)

	assert.Equal(t, 2, c1.intereses.Size())

	c1.AgregarInteres([]string{"IA", "Hardware"})

	assert.Equal(t, 4, c1.intereses.Size())
}

func TestObtenerNombreDeComunidad(t *testing.T) {
	_, alb, rod, mig := setupUsers()
	_, c1, _, _ := setupComunidades(alb, rod, mig)

	assert.Equal(t, "GrupoDeAlbertito", c1.ObtenerNombreDeComunidad())
}

func TestObtenerIdDeComunidad(t *testing.T) {
	_, alb, rod, mig := setupUsers()
	_, c1, _, _ := setupComunidades(alb, rod, mig)

	assert.Equal(t, 1, c1.ObtenerIdDeComunidad())
}

//Test de GestorComunides

func TestBuscarComunidad(t *testing.T) {
	_, alb, rod, mig := setupUsers()
	gc, c1, c2, c3 := setupComunidades(alb, rod, mig)

	com1, err1 := gc.BuscarComunidad(c1.id_comunidad)
	com2, err2 := gc.BuscarComunidad(c2.id_comunidad)
	com3, err3 := gc.BuscarComunidad(c3.id_comunidad)

	assert.Equal(t, c1, com1)
	assert.Equal(t, c2, com2)
	assert.Equal(t, c3, com3)

	assert.NoError(t, err1)
	assert.NoError(t, err2)
	assert.NoError(t, err3)
}

func TestUnirseAComunidad(t *testing.T) {
	_, alb, rod, mig := setupUsers()
	gc, c1, _, _ := setupComunidades(alb, rod, mig)

	assert.Equal(t, 1, c1.miembros_comunidad.Size())
	assert.Equal(t, 1, c1.admins_comunidad.Size())

	gc.UnirseAComunidad(rod, c1.id_comunidad)

	assert.Equal(t, 2, c1.miembros_comunidad.Size())
	assert.Equal(t, 1, c1.admins_comunidad.Size())
}

func TestEliminarUsuario(t *testing.T) {
	_, alb, rod, mig := setupUsers()
	gc, c1, _, _ := setupComunidades(alb, rod, mig)

	assert.Equal(t, 1, c1.miembros_comunidad.Size())

	c1.AgregarMiembro(rod)
	c1.AgregarMiembro(mig)

	assert.Equal(t, 3, c1.miembros_comunidad.Size())

	gc.EliminarMiembro(c1.id_comunidad, rod.ObtenerID())

	assert.Equal(t, 2, c1.miembros_comunidad.Size())
}

func TestFusionarComunidades(t *testing.T) {
	_, alb, rod, mig := setupUsers()
	gc, c1, c2, _ := setupComunidades(alb, rod, mig)

	c1.AgregarPublicacion("Boca-Riber", "Este domingo se juega el superclasico!!!", alb.ObtenerNombre(), []string{"#VasACorrerGallina"})
	c2.AgregarPublicacion("Mi libro fav", "Me encanta leer mi libro fav", rod.ObtenerNombre(), []string{"#LecturaDelDia"})

	assert.Equal(t, 1, c1.miembros_comunidad.Size())
	assert.Equal(t, 1, c1.admins_comunidad.Size())
	assert.Equal(t, 2, c1.intereses.Size())
	assert.Equal(t, 1, len(c1.publicaciones_comunidad.ToSlice()))

	err := gc.FusionarComunidades(c1.id_comunidad, c2.id_comunidad)

	assert.NoError(t, err)
	assert.Equal(t, 2, c1.miembros_comunidad.Size())
	assert.Equal(t, 2, c1.admins_comunidad.Size())
	assert.Equal(t, 4, c1.intereses.Size())
	assert.Equal(t, 2, len(c1.publicaciones_comunidad.ToSlice()))
}

//Test de verificadores

func TestErrorCrearComunidadSinCreadorYSinNombre(t *testing.T) {
	_, alb, _, _ := setupUsers()
	gc := setupGestor()
	_, err := CrearComunidad(alb, gc, "", "hola soy alberto unanse a mi grupo", []string{"Programacion", "Videojuegos"})

	assert.Error(t, err)

	_, err1 := CrearComunidad(nil, gc, "GrupoAlberto", "hola soy alberto unanse a mi grupo", []string{"Programacion", "Videojuegos"})

	assert.Error(t, err1)
}

func TestErrorNombreDeComunidadRepetido(t *testing.T) {
	_, alb, rod, _ := setupUsers()
	gc := setupGestor()
	_, err := CrearComunidad(alb, gc, "Grupo01", "hola soy alberto unanse a mi grupo", []string{"Programacion", "Videojuegos"})

	assert.NoError(t, err)

	_, err1 := CrearComunidad(rod, gc, "Grupo01", "hola soy alberto unanse a mi grupo", []string{"Programacion", "Videojuegos"})

	assert.Error(t, err1)
}

func TestErrorAgregarUsuarioNil(t *testing.T) {
	_, alb, rod, mig := setupUsers()
	_, c1, _, _ := setupComunidades(alb, rod, mig)

	err := c1.AgregarMiembro(nil)

	assert.Error(t, err)
}

func TestErrorAgregarUsuarioRepetido(t *testing.T) {
	_, alb, rod, mig := setupUsers()
	_, c1, _, _ := setupComunidades(alb, rod, mig)

	err1 := c1.AgregarMiembro(rod)

	assert.NoError(t, err1)

	err2 := c1.AgregarMiembro(rod)

	assert.Error(t, err2)
}

func TestErrorBuscarIdConNumeroCero(t *testing.T) {
	_, alb, rod, mig := setupUsers()
	gc, _, _, _ := setupComunidades(alb, rod, mig)

	_, err := gc.BuscarComunidad(0)

	assert.Error(t, err)
}

func TestErrorBuscarComunidadConNumeroMenorQueCero(t *testing.T) {
	_, alb, rod, mig := setupUsers()
	gc, _, _, _ := setupComunidades(alb, rod, mig)

	_, err := gc.BuscarComunidad(-1)

	assert.Error(t, err)
}

func TestErrorUnirseAComunidadConUserNil(t *testing.T) {
	_, alb, rod, mig := setupUsers()
	gc, c1, _, _ := setupComunidades(alb, rod, mig)

	err := gc.UnirseAComunidad(nil, c1.id_comunidad)

	assert.Error(t, err)
}

func TestErrorFusionarComunidadesIncompatibles(t *testing.T) {
	_, alb, rod, _ := setupUsers()
	gc := setupGestor()

	c1, _ := CrearComunidad(alb, gc, "Grupo01", "hola soy alberto unanse a mi grupo", []string{"Programacion", "Videojuegos"})
	c2, _ := CrearComunidad(rod, gc, "Grupo02", "hola soy alberto unanse a mi grupo", []string{"Videojuegos"})

	err := gc.FusionarComunidades(c1.id_comunidad, c2.id_comunidad)

	assert.Error(t, err)
}

func TestErrorFusionarComunidadAConUnaComunidadNoRegistrada(t *testing.T) {
	_, alb, _, _ := setupUsers()
	gc := setupGestor()

	c1, _ := CrearComunidad(alb, gc, "Grupo01", "hola soy alberto unanse a mi grupo", []string{"Programacion", "Videojuegos"})

	err := gc.FusionarComunidades(c1.id_comunidad, 32)

	assert.Error(t, err)
	fmt.Print(err)
}

func TestErrorFusionarComunidadesConIdNegativo(t *testing.T) {
	_, alb, _, _ := setupUsers()
	gc := setupGestor()

	c1, _ := CrearComunidad(alb, gc, "Grupo01", "hola soy alberto unanse a mi grupo", []string{"Programacion", "Videojuegos"})

	err := gc.FusionarComunidades(c1.id_comunidad, -1)

	assert.Error(t, err)
	fmt.Print(err)
}
