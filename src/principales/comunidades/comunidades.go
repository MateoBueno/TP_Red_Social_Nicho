package comunidades

import (
	"errors"
	"trabajo-practico-grupal-las-cuatro-cafeteras/src/principales/publicaciones"
	"trabajo-practico-grupal-las-cuatro-cafeteras/src/principales/usuarios"
	"trabajo-practico-grupal-las-cuatro-cafeteras/src/soporte/estructuras/set"
	"trabajo-practico-grupal-las-cuatro-cafeteras/src/soporte/estructuras/stack"
)

// Estructura de la comunidad
type Comunidad struct {
	id_comunidad            int                                      //id de la comunidad
	nombre_comunidad        string                                   //Nombre de la comunidad
	descripcion_comunidad   string                                   //Descripcion de la comunidad
	miembros_comunidad      *set.MapSet[int]                         //Un set que almacena a los miembros de la comunidad por su id
	admins_comunidad        *set.MapSet[int]                         //Un set que almacena a los administradores de la comunidad por su id
	publicaciones_comunidad *stack.Stack[*publicaciones.Publicacion] //Una stack para mostrar las publicaciones de la comunidad
	intereses               *set.Set[string]                         //Un set que almacena los intereses de cada comunidad
}

// Funcion para crear comunidades, pasandole, el nombre y la descripcion y al creador de la comunidad
// Retorna la comunidad creada y un error
func CrearComunidad(creador *usuarios.Usuario, gc *GestorComunidades, nombre, descripcion string, intereses []string) (*Comunidad, error) {
	//Verificamos que los campos obligatorios de creador y nombre de la comunidad no esten vacios
	if creador == nil || nombre == "" {
		return nil, errors.New("faltan por completar algunos campos obligatorios")
	}

	//Verificamos que el nombre pasado por parametro para la comunidad no este registrado
	if gc.nombreValido(nombre) {
		return nil, errors.New("el nombre ya se encuentra registrado por otra comunidad")
	}

	//Variable para el id de la comunidad
	gc.Proximo_ID++
	nuevo_ID := gc.Proximo_ID

	//Guardamos la comunidad en el map de comunidades con el id como clave y le asignamos sus parametros como valor del map
	nuevaComunidad := &Comunidad{
		id_comunidad:            nuevo_ID,
		nombre_comunidad:        nombre,
		descripcion_comunidad:   descripcion,
		miembros_comunidad:      set.NewMapSet(creador.ObtenerID()),
		admins_comunidad:        set.NewMapSet(creador.ObtenerID()),
		publicaciones_comunidad: stack.NewStack[*publicaciones.Publicacion](),
		intereses:               set.NewSet[string](intereses...),
	}

	gc.Comunidades[nuevo_ID] = nuevaComunidad //Guardamos la nueva comunidad en el mapa del gestor

	//Retornamos la comunidad recien creada con sus parametros correspondientes y nil
	return nuevaComunidad, nil
}

// Funcion para agregar miembros a una comunidad
// Agrega al miembro y retorna un error
func (c *Comunidad) AgregarMiembro(user *usuarios.Usuario) error {
	//Verificamos que se hayan completado los parametros
	if user == nil {
		return errors.New("faltan campos obligatorios por completar")
	}

	//Verificamos si el usuario ya se encuentra en la comunidad
	if c.miembros_comunidad.Contains(user.ObtenerID()) {
		return errors.New("el usuario ya se encuentra en la comunidad")
	}

	//Agregamos al usuario en la comunidad
	c.miembros_comunidad.Add(user.ObtenerID())

	return nil
}

// Funcion para verificar si un usuario es miembro de una comunidad
func (c *Comunidad) EsMiembro(user *usuarios.Usuario) bool {
	if user == nil {
		return false
	}

	return c.miembros_comunidad.Contains(user.ObtenerID())
}

// Funcion que retorna el nombre de la comunidad
func (c *Comunidad) ObtenerNombreDeComunidad() string {
	return c.nombre_comunidad
}

// Funcion que retorna el id de la comunidad
func (c *Comunidad) ObtenerIdDeComunidad() int {
	return c.id_comunidad
}

func (c *Comunidad) ObtenerDescripcionComunidad() string {
	return c.descripcion_comunidad
}

// Función en tu paquete 'comunidades'
func (c *Comunidad) ObtenerMiembrosDeComunidad(g *usuarios.GestorDeUsuarios) ([]*usuarios.Usuario, error) {
	//Obtienes los IDs de los miembros de la comunidad
	idsDeUsuarios := c.miembros_comunidad.Values()

	//Creas un slice para guarda los id´s de los miembros de la comunidad
	usuariosComunidad := make([]*usuarios.Usuario, 0)

	//Por cada id, pides el objeto Usuario
	for _, id := range idsDeUsuarios {
		usuario, err := g.ObtenerUsuarioPorID(id) //Obtenemos los usuarios por su id

		//Si el usuario existe lo agregamos al slice
		if err == nil {
			usuariosComunidad = append(usuariosComunidad, usuario)
		}
	}

	return usuariosComunidad, nil
}

func (c *Comunidad) ObtenerAdminsDeComunidad(g *usuarios.GestorDeUsuarios) ([]*usuarios.Usuario, error) {
	idsDeAdmins := c.admins_comunidad.Values()

	adminsComunidad := make([]*usuarios.Usuario, 0)

	for _, id := range idsDeAdmins {
		admin, err := g.ObtenerUsuarioPorID(id)

		if err == nil {
			adminsComunidad = append(adminsComunidad, admin)
		}
	}

	return adminsComunidad, nil
}

func (c *Comunidad) ObtenerCantidadMiembros() int {
	return c.miembros_comunidad.Size()
}

// Funcion para obtener intereses de una comunidad
func (c *Comunidad) ObtenerIntereses() []string {
	if c == nil || c.intereses == nil {
		return []string{}
	}
	return c.intereses.Values()
}

// Funcion para agregar una publicacion en el feed de la comunidad
func (c *Comunidad) AgregarPublicacion(titulo, contenido, autor string, tags []string) {
	publicacion, _ := publicaciones.CrearPublicacion(titulo, contenido, autor, tags) //Creamos la publicacion
	c.publicaciones_comunidad.Push(publicacion)                                      //Agregamos la publicacion a la stack
}

// Funcion para mostrar el feed de la comunidad
func (c *Comunidad) ObtenerFeedDeLaComunidad() []*publicaciones.Publicacion {
	return c.publicaciones_comunidad.ToSlice()
}

// Funcion para agregar intereses
func (c *Comunidad) AgregarInteres(intereses []string) {
	c.intereses.Add(intereses...) //Agregamos los intereses al set
}

//
