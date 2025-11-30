package usuarios

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func setupGestor() *GestorDeUsuarios {
	return NewGestorDeUsuarios()
}

func setupUsers() (*GestorDeUsuarios, *Usuario, *Usuario, *Usuario) {
	g := setupGestor()
	alberto, _ := Registrar(g, "Alberto", "alberto@gmail.com", "Machoal1", []string{"Deportes", "Música"})
	rodolfo, _ := Registrar(g, "Rodolfo", "rodolfo@gmail.com", "Ch1quit", []string{"Cine", "Lectura"})
	miguel, _ := Registrar(g, "Miguel", "miguelito@yahoo.com", "Bokita12", []string{"Programación", "Libros", "Plantas"})

	return g, alberto, rodolfo, miguel
}

func TestGestorUsuarios(t *testing.T) {
	g := setupGestor()
	assert.NotNil(t, g)
	assert.NotNil(t, g.ultimoID)
	assert.NotNil(t, g.usuarios)
	assert.NotNil(t, g.emailIndex)
}

//Test de Usuarios

func TestRegistrarUsuarios(t *testing.T) {
	_, alb, _, _ := setupUsers()
	assert.NotNil(t, alb)
	assert.NotNil(t, alb.id)
	assert.NotNil(t, alb.nombre)
	assert.NotNil(t, alb.fechaAlta)
	assert.NotNil(t, alb.intereses)
	assert.NotNil(t, alb.email)
	assert.NotNil(t, alb.clave)
	assert.NotNil(t, alb.activo)

	assert.Equal(t, 1, alb.id)
	assert.Equal(t, "Alberto", alb.nombre)
	assert.Equal(t, time.Now().Format("02-01-2006"), alb.fechaAlta)
	assert.Equal(t, []string{"deportes", "música"}, alb.intereses)
	assert.Equal(t, "alberto@gmail.com", alb.email)
	assert.Equal(t, "Machoal1", alb.clave)
	assert.True(t, alb.activo)
}
func TestObtenerNombre(t *testing.T) {
	_, alb, _, _ := setupUsers()

	assert.Equal(t, "Alberto", alb.ObtenerNombre())
}

func TestObtenerId(t *testing.T) {
	_, alb, _, _ := setupUsers()

	assert.Equal(t, 1, alb.ObtenerID())
}

func TestObtenerEmail(t *testing.T) {
	_, alb, _, _ := setupUsers()

	assert.Equal(t, "alberto@gmail.com", alb.ObtenerEmail())
}

func TestObtenerIntereses(t *testing.T) {
	_, alb, _, _ := setupUsers()

	assert.Equal(t, []string{"deportes", "música"}, alb.ObtenerIntereses())
}

func TestAgregarIntereses(t *testing.T) {
	_, alb, _, _ := setupUsers()

	assert.Equal(t, []string{"deportes", "música"}, alb.intereses)

	alb.AgregarInteres("libros")

	assert.Equal(t, []string{"deportes", "música", "libros"}, alb.intereses)
}

//Tests de Gestor de usuarios

func TestObtenerUsuariosPorEmail(t *testing.T) {
	g, alb, _, _ := setupUsers()

	u, _ := g.ObtenerUsuarioPorEmail(alb.email)
	assert.Equal(t, u, alb)
}

func TestObtenerUsuariosPorId(t *testing.T) {
	g, alb, _, _ := setupUsers()

	u, _ := g.ObtenerUsuarioPorID(alb.id)
	assert.Equal(t, u, alb)
}

func TestEliminarUsuario(t *testing.T) {
	g, alb, _, _ := setupUsers()

	assert.NotNil(t, alb)

	err := g.eliminarUsuario(alb.id)

	assert.NoError(t, err)

	a, err1 := g.ObtenerUsuarioPorID(alb.id)
	assert.Nil(t, a)
	assert.Error(t, err1)
}

func TestActualizarEmail(t *testing.T) {
	g, alb, _, _ := setupUsers()

	assert.Equal(t, "alberto@gmail.com", alb.email)

	g.actualizarEmail(alb.id, "alb@gmail.com")

	assert.Equal(t, "alb@gmail.com", alb.email)
}

func TestUsuariosActivos(t *testing.T) {
	g, alb, rod, mig := setupUsers()

	assert.True(t, alb.activo)
	assert.True(t, rod.activo)
	assert.True(t, mig.activo)

	activos := g.UsuariosActivos()

	assert.Equal(t, 3, len(activos))
}

func TestUsuariosActivosPorInteres(t *testing.T) {
	g, alb, rod, mig := setupUsers()

	assert.NotNil(t, alb)
	assert.NotNil(t, rod)
	assert.NotNil(t, mig)

	activos := g.UsuariosActivosPorInteres("Música")

	assert.Equal(t, 1, len(activos))

}

func TestDesactivarUsuario(t *testing.T) {
	g, alb, _, _ := setupUsers()

	assert.True(t, alb.activo)

	g.desactivar(alb.id)

	assert.False(t, alb.activo)
}

func TestReactivarUsuario(t *testing.T) {
	g, alb, _, _ := setupUsers()

	assert.True(t, alb.activo)

	g.desactivar(alb.id)

	assert.False(t, alb.activo)

	g.reactivar(alb.id)

	assert.True(t, alb.activo)
}

//Test verificadores

func TestCrearUsuarioConNombreInvalido(t *testing.T) {
	g := NewGestorDeUsuarios()
	user, err := Registrar(g, "", "mateo@gmail.com", "Dualipazo12", []string{"Boca jrs", "Programacion"})

	assert.Nil(t, user)
	assert.Error(t, err)
	fmt.Print(err)
}

func TestEmailDeUsaruioInvalido(t *testing.T) {
	g := NewGestorDeUsuarios()
	user, err := Registrar(g, "Mateo", "mateo@dios.com", "Dualipazo12", []string{"Boca jrs", "Programacion"})

	assert.Nil(t, user)
	assert.Error(t, err)
	fmt.Print(err)
}

func TestUsuariosConEmailRepetido(t *testing.T) {
	g := NewGestorDeUsuarios()
	user1, err1 := Registrar(g, "Mateo", "mateo@gmail.com", "Dualipazo1", []string{"Boca jrs", "Programacion"})
	user2, err2 := Registrar(g, "Matias", "mateo@gmail.com", "Untref2", []string{"Boca jrs", "Programacion"})

	assert.NotNil(t, user1)
	assert.Nil(t, user2)
	assert.Error(t, err2)
	fmt.Println(err1)
	fmt.Println(err2)
}

func TestContraseñaInvalida(t *testing.T) {
	g := NewGestorDeUsuarios()
	user1, err1 := Registrar(g, "Mateo", "mateo@gmail.com", "dualipaso", []string{"Boca jrs", "Programacion"})

	assert.Nil(t, user1)
	fmt.Println(err1)
}

func TestContraseñaRepetida(t *testing.T) {
	g := NewGestorDeUsuarios()
	user1, _ := Registrar(g, "Mateo", "mateo@gmail.com", "Dualipazo1", []string{"Boca jrs", "Programacion"})
	user2, err2 := Registrar(g, "Matias", "matias@gmail.com", "Dualipazo1", []string{"Boca jrs", "Programacion"})

	assert.NotNil(t, user1)
	assert.Nil(t, user2)
	assert.Error(t, err2)
	fmt.Println(err2)
}

func TestIdNoRepetidos(t *testing.T) {
	_, alb, rod, mig := setupUsers()

	assert.NotNil(t, alb)
	assert.NotNil(t, rod)
	assert.NotNil(t, mig)

	assert.Equal(t, 1, alb.id)
	assert.Equal(t, 2, rod.id)
	assert.Equal(t, 3, mig.id)
}
