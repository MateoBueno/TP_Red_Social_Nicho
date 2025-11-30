package comunidades

import (
	"errors"
	"trabajo-practico-grupal-las-cuatro-cafeteras/src/principales/usuarios"
)

// Estructura para gestionar la comunidad
type GestorComunidades struct {
	Comunidades map[int]*Comunidad //Mapa de comunidades con id(int) como clave y la comunidad como valor
	Proximo_ID  int                //Variable para los id de las comunidades
}

// ResetComunidades limpia el gestor de comunidades para empezar desde cero.
func (gc *GestorComunidades) ResetComunidades() {
	gc.Comunidades = make(map[int]*Comunidad)
	gc.Proximo_ID = 0
}

// Funcion para crear un gestor de comunidades
// Retorna un gestor de comunidades
func NewGestorComunidades() *GestorComunidades {
	return &GestorComunidades{
		Comunidades: make(map[int]*Comunidad),
		Proximo_ID:  0,
	}
}

// Funcion para buscar comunidades
// Retorna la comunidad si la encuentra y un error
func (gc *GestorComunidades) BuscarComunidad(id_com int) (*Comunidad, error) {
	if id_com <= 0 {
		return nil, errors.New("el id debe ser mayor a 0")
	}

	com, ok := gc.Comunidades[id_com]

	if !ok {
		return nil, errors.New("no se encontro registrada la comunidad")
	}

	return com, nil
}

// Funcion para que un usuario pueda buscar y unirse a una comunidad
func (gc *GestorComunidades) UnirseAComunidad(user *usuarios.Usuario, idComunidad int) error {
	comunidad, err := gc.BuscarComunidad(idComunidad)
	if err != nil {
		return err
	}

	//Verificamos que el usuario sea válido
	if user == nil {
		return errors.New("el usuario no es válido")
	}

	return comunidad.AgregarMiembro(user)
}

// Funcion para eliminar un usuario pasado por parametro en una comunidad pasada por parametro
// Se busca dentro de la comunidad al usuario y si lo encuentra lo elimina, sino retorna un error
func (gc *GestorComunidades) EliminarMiembro(idComunidad int, idUsuario int) error {
	com, err := gc.BuscarComunidad(idComunidad) //Almacenamos la comunidad y un booleano para chequear que existe

	//En caso de que no exista la comunidad retornamos un error
	if err != nil {
		return err
	}

	com.miembros_comunidad.Remove(idUsuario) //Eliminamos al usuario de la comunidad
	com.admins_comunidad.Remove(idUsuario)   // Y de admin, por si acaso

	return nil
}

// Funcion para verificar si el nombre de la comunidad se repite
func (gc *GestorComunidades) nombreValido(nombre_com string) bool {
	//Recorremos el mapa de comunidades
	for _, c := range gc.Comunidades {
		//Verificamos que no se repita el nombre, en tal caso mostramos un error
		if c.nombre_comunidad == nombre_com {
			return true
		}
	}

	return false
}

// Funcion para fusionar las comunidades pasadas por parametro
func (gc *GestorComunidades) FusionarComunidades(idA, idB int) error {
	ok, err := gc.verificarSimilitud(idA, idB) //Booleano para verificar que las comunidades se puedan fusionar

	//Verificamos que no haya ningun error
	if err != nil {
		return err
	}

	//Verificamos
	if !ok {
		return errors.New("comunidades incompatibles, deben tener al menos 2 intereses en comun")
	}

	//Fusionamos a la comunidad A con la comunidad B
	gc.Comunidades[idA].miembros_comunidad.UnionWith(gc.Comunidades[idB].miembros_comunidad)
	gc.Comunidades[idA].admins_comunidad.UnionWith(gc.Comunidades[idB].admins_comunidad)
	gc.Comunidades[idA].intereses.UnionWith(gc.Comunidades[idB].intereses)
	gc.Comunidades[idA].publicaciones_comunidad.AbsorberPila(gc.Comunidades[idB].publicaciones_comunidad)

	delete(gc.Comunidades, idB) //Eliminamos la comunidad B

	return nil
}

// Funcion para verificar que las comunidades se puedan fusionar
func (gc *GestorComunidades) verificarSimilitud(idA, idB int) (bool, error) {
	//Verificamos que los id's no sean menores o iguales a 0
	if idA <= 0 || idB <= 0 {
		return false, errors.New("ids incorrectos")
	}

	_, okA := gc.Comunidades[idA] //Almacenamos un booleano para verificar si la comunidad esta registrada
	_, okB := gc.Comunidades[idB] //Almacenamos un booleano para verificar si la comunidad esta registrada

	//Verificamos que las comunidades existan
	if !okA || !okB {
		return false, errors.New("alguna de las comunidades no esta registrada en el sistema")
	}

	intereses_comunes := gc.Comunidades[idA].intereses.Intersection(gc.Comunidades[idB].intereses) //Generamos la interseccion de los intereses de ambas comunidad

	return intereses_comunes.Size() >= 2, nil //Retornamos si son compatibles o no
}

// ObtenerTodasComunidades retorna el mapa completo de comunidades.
func (gc *GestorComunidades) ObtenerTodasComunidades() map[int]*Comunidad {
	return gc.Comunidades
}
func (gc *GestorComunidades) ObtenerComunidadesDeUsuario(user *usuarios.Usuario) []*Comunidad {
	if gc == nil || user == nil {
		return []*Comunidad{}
	}

	resultado := make([]*Comunidad, 0)

	// Recorrer todas las comunidades
	for _, comunidad := range gc.Comunidades {
		if comunidad.EsMiembro(user) {
			resultado = append(resultado, comunidad)
		}
	}

	return resultado
}
