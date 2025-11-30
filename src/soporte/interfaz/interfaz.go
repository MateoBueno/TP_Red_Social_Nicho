package interfaz

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"trabajo-practico-grupal-las-cuatro-cafeteras/src/principales/comunidades"
	"trabajo-practico-grupal-las-cuatro-cafeteras/src/principales/estadisticas"
	"trabajo-practico-grupal-las-cuatro-cafeteras/src/principales/publicaciones"
	"trabajo-practico-grupal-las-cuatro-cafeteras/src/principales/recomendaciones"
	"trabajo-practico-grupal-las-cuatro-cafeteras/src/principales/relaciones"
	"trabajo-practico-grupal-las-cuatro-cafeteras/src/principales/usuarios"
)

// ---- INTERFAZ POR CONSOLA - LAS CUATRO CAFETERAS ----

// Funcion para la lectura de la opcion pasadas por consola
func leerOpcion() string {
	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	return strings.TrimSpace(input)
}

// Funcion para pausar pidiendole al usuario que presione Enter para continuar.
func pausar() {
	fmt.Println("\nPresiona Enter para continuar...")
	bufio.NewReader(os.Stdin).ReadString('\n')
}

// Funcion que maneja el menú principal de la aplicación.
func EjecutarCLIInteractiva(gu *usuarios.GestorDeUsuarios, gc *comunidades.GestorComunidades) {
	menuPrincipalInicial(gu, gc)
}

// Funcion que muestra el menú principal antes de iniciar sesión/registro.
func menuPrincipalInicial(gu *usuarios.GestorDeUsuarios, gc *comunidades.GestorComunidades) {
	// Simula la impresión de inicio como en ejemplo_ejecucion.txt
	fmt.Println("===============================================================================")
	fmt.Println("MENÚ PRINCIPAL INICIAL")
	fmt.Println("===============================================================================")

	fmt.Println("\n=== Red Social de Nicho ===")
	fmt.Println("Sistema de gestión de usuarios, comunidades y publicaciones")
	fmt.Println("\nBienvenido al sistema.")
	fmt.Println("Para comenzar, puedes crear datos de ejemplo")
	fmt.Println("o empezar con un sistema vacío.")

	for {
		fmt.Println("\n=== MENÚ PRINCIPAL ===")
		fmt.Println("1. Registrarse")
		fmt.Println("2. Iniciar sesión")
		fmt.Println("3. Listar usuarios")
		fmt.Println("4. Ver estadísticas generales")
		fmt.Println("5. Crear datos de ejemplo")
		fmt.Println("6. Salir")

		fmt.Print("\nSelecciona una opción: ")
		opcionStr := leerOpcion()
		opcion, err := strconv.Atoi(opcionStr)

		if err != nil {
			fmt.Println("\n❌ Error: Opción no válida. Ingresa un número.")
			pausar()
			continue
		}

		switch opcion {
		case 1:
			manejarRegistroUsuario(gu)
			pausar()
		case 2:
			manejarInicioSesion(gu, gc)
			pausar()
		case 3:
			manejarListarUsuarios(gu)
			pausar()
		case 4:
			manejarEstadisticasGenerales(gu, gc)
			pausar()
		case 5:
			manejarDatosDeEjemplo(gu, gc)
			pausar()
		case 6:
			fmt.Println("\n===============================================================================")
			fmt.Println("VOLVER AL MENÚ PRINCIPAL")
			fmt.Println("===============================================================================")
			return
		default:
			fmt.Println("\n❌ Opción no reconocida. Intenta de nuevo.")
			pausar()
		}
	}
}

// Funcion en la interfaz para registrar al usuario en el sistema
func manejarRegistroUsuario(g *usuarios.GestorDeUsuarios) {
	fmt.Println("\n===============================================================================")
	fmt.Println("REGISTRO DE NUEVO USUARIO")
	fmt.Println("===============================================================================")

	fmt.Print("\nIngrese el nombre completo: ")
	nombre := leerOpcion()

	fmt.Print("Ingrese el email: ")
	email := leerOpcion()

	fmt.Print("Ingrese la clave: ")
	clave := leerOpcion()

	fmt.Print("Ingrese sus intereses (separados por comas): ")
	interesesStr := leerOpcion()

	// Convertir la cadena de intereses separada por comas en un slice de strings
	var intereses []string
	if interesesStr != "" {
		intereses = strings.Split(interesesStr, ",")
		for i, v := range intereses {
			intereses[i] = strings.TrimSpace(v)
		}
	}

	// Llamar a la función de registro del módulo de usuarios
	nuevoUsuario, err := usuarios.Registrar(g, nombre, email, clave, intereses)

	if err != nil {
		fmt.Printf("\n❌ Error al registrar usuario: %v\n", err)
		return
	}

	// Mostrar mensaje de éxito y datos del usuario (similar al ejemplo de ejecución)
	fmt.Println("\n✅ Usuario registrado exitosamente!")
	fmt.Printf("ID: %d\n", nuevoUsuario.ObtenerID())
	fmt.Printf("   Nombre: %s\n", nuevoUsuario.ObtenerNombre())
	fmt.Printf("   Email: %s\n", nuevoUsuario.ObtenerEmail())
	fmt.Printf("   Intereses: %s\n", strings.Join(nuevoUsuario.ObtenerIntereses(), ", ")) // Usamos los intereses normalizados
}

// Funcion para iniciar sesion en la interfaz
func manejarInicioSesion(gu *usuarios.GestorDeUsuarios, gc *comunidades.GestorComunidades) {
	fmt.Println("\n===============================================================================")
	fmt.Println("INICIAR SESIÓN")
	fmt.Println("===============================================================================")

	fmt.Print("\nIngrese su email: ")
	email := leerOpcion()

	fmt.Print("Ingrese su clave: ")
	clave := leerOpcion()

	usuario, err := gu.ObtenerUsuarioPorEmail(email)

	if err != nil {
		fmt.Printf("\n❌ Error al iniciar sesión: Usuario no encontrado con ese email.\n")
		return
	}

	// Verificar clave (Simulación)
	if usuario.ObtenerClave() != clave {
		fmt.Println("\n❌ Error: Clave incorrecta. Intente de nuevo.")
		return
	}

	// Verificar estado de actividad
	if !usuario.ObtenerEstado() {
		fmt.Println("\n❌ Error: El usuario está inactivo. Contacte al administrador.")
		return
	}

	// Inicio de sesión exitoso
	fmt.Println("\n✅ Sesión iniciada correctamente!")
	fmt.Printf("Bienvenido/a, %s\n", usuario.ObtenerNombre())

	// Transición al menú del usuario autenticado
	menuUsuarioAutenticado(usuario, gu, gc)
}

// Funcion para el menú del usuario autenticado
func menuUsuarioAutenticado(usuario *usuarios.Usuario, gu *usuarios.GestorDeUsuarios, gc *comunidades.GestorComunidades) {
	for {
		fmt.Println("\n===============================================================================")
		fmt.Printf("MENÚ DE USUARIO - %s\n", usuario.ObtenerNombre())
		fmt.Println("===============================================================================")

		fmt.Println("1. Ver mi perfil")
		fmt.Println("2. Gestionar relaciones")
		fmt.Println("3. Gestionar comunidades")
		fmt.Println("4. Gestionar publicaciones")
		fmt.Println("5. Ver recomendaciones")
		fmt.Println("6. Ver mis estadísticas")
		fmt.Println("7. Cerrar sesión")

		fmt.Print("\nSelecciona una opción: ")
		opcionStr := leerOpcion()
		opcion, err := strconv.Atoi(opcionStr)

		if err != nil {
			fmt.Println("\n❌ Error: Opción no válida. Ingresa un número.")
			pausar()
			continue
		}

		switch opcion {
		case 1:
			manejarVerPerfil(usuario, gc)
			pausar()
		case 2:
			menuGestionRelaciones(usuario, gu)
			pausar()
		case 3:
			menuGestionComunidades(usuario, gu, gc)
			pausar()
		case 4:
			menuGestionPublicaciones(usuario, gu, gc)
			pausar()
		case 5:
			manejarVerRecomendaciones(usuario, gu, gc)
			pausar()
		case 6:
			manejarMisEstadisticas(usuario, gu, gc)
			pausar()
		case 7:
			fmt.Printf("\n✅ Sesión cerrada exitosamente.\n")
			fmt.Printf("¡Hasta luego, %s!\n", usuario.ObtenerNombre())
			return
		default:
			fmt.Println("\n❌ Opción no reconocida. Intenta de nuevo.")
			pausar()
		}
	}
}

// Función para manejar la lista de usuarios.
func manejarListarUsuarios(g *usuarios.GestorDeUsuarios) {
	fmt.Println("\n===============================================================================")
	fmt.Println("LISTAR USUARIOS")
	fmt.Println("===============================================================================")
	fmt.Println("\n=== LISTA DE USUARIOS ===")

	usuariosActivos := g.UsuariosActivos()

	//Verificar la cantidad de usarios activos
	if len(usuariosActivos) == 0 {
		fmt.Println("\n❌ No hay usuarios activos registrados en el sistema.")
		return
	}

	totalUsuarios := 0

	//Iteracion para listar los usuarios activos
	for _, u := range usuariosActivos {
		estado := "Inactivo"
		if u.ObtenerEstado() {
			estado = "Activo"
		}

		fmt.Printf("\nID: %d | Nombre: %s | Email: %s\n", u.ObtenerID(), u.ObtenerNombre(), u.ObtenerEmail())
		fmt.Printf("Intereses: %s\n", strings.Join(u.ObtenerIntereses(), ", "))
		fmt.Printf("Estado: %s | Fecha de registro: %s\n", estado, u.ObtenerFechaAlta())

		totalUsuarios++
	}

	fmt.Printf("\nTotal de usuarios: %d\n", totalUsuarios)
}

// Funcion para calcular y mostrar las estadísticas del sistema.
func manejarEstadisticasGenerales(gu *usuarios.GestorDeUsuarios, gc *comunidades.GestorComunidades) {
	fmt.Println("\n===============================================================================")
	fmt.Println("VER ESTADÍSTICAS GENERALES")
	fmt.Println("===============================================================================")

	stats := estadisticas.CalcularEstadisticas(gu, gc)

	fmt.Println("\n=== ESTADÍSTICAS GENERALES DEL SISTEMA ===")

	// Sección Usuarios
	fmt.Println("\n📊 Usuarios:")
	fmt.Printf("   - Total de usuarios: %d\n", stats.TotalUsuarios)
	fmt.Printf("   - Usuarios activos: %d\n", stats.UsuariosActivos)
	fmt.Printf("   - Usuarios inactivos: %d\n", stats.UsuariosInactivos)

	// Sección Relaciones
	fmt.Println("\n📊 Relaciones:")
	fmt.Printf("   - Total de relaciones: %d\n", stats.TotalRelaciones)
	fmt.Printf("   - Promedio de seguidos por usuario: %.2f\n", stats.PromedioSeguidos)
	if stats.MaxSeguidoresNombre != "" {
		fmt.Printf("   - Usuario con más seguidores: %s (%d seguidores)\n", stats.MaxSeguidoresNombre, stats.MaxSeguidoresCantidad)
	} else {
		fmt.Println("   - Usuario con más seguidores: N/A (No hay relaciones)")
	}

	// Sección Comunidades
	fmt.Println("\n📊 Comunidades:")
	fmt.Printf("   - Total de comunidades: %d\n", stats.TotalComunidades)
	fmt.Printf("   - Miembros promedio por comunidad: %.2f\n", stats.PromedioMiembros)
	if stats.ComunidadMasGrandeNombre != "" {
		fmt.Printf("   - Comunidad más grande: %s (%d miembros)\n", stats.ComunidadMasGrandeNombre, stats.ComunidadMasGrandeMiembros)
	} else {
		fmt.Println("   - Comunidad más grande: N/A (No hay comunidades)")
	}

	// Grupo más activo
	if stats.GrupoMasActivoID != 0 {
		if grupo, err := gc.BuscarComunidad(stats.GrupoMasActivoID); err == nil {
			fmt.Printf("   - Grupo más activo: %s (%d publicaciones)\n", grupo.ObtenerNombreDeComunidad(), stats.GrupoMasActivoPublicaciones)
		} else {
			fmt.Println("   - Grupo más activo: N/A (Error al buscar comunidad)")
		}
	} else {
		fmt.Println("   - Grupo más activo: N/A (No hay comunidades con publicaciones)")
	}

	// Histograma de tamaños de grupos
	fmt.Println("   - Distribución de tamaño de grupos (Miembros):")
	if len(stats.HistogramaTamanios) > 0 {

		// Ordenar las claves (tamaños) del histograma para una mejor visualización
		var sizes []int
		for size := range stats.HistogramaTamanios {
			sizes = append(sizes, size)
		}
		sort.Ints(sizes)

		for _, size := range sizes {
			count := stats.HistogramaTamanios[size]
			fmt.Printf("     - %d miembros: %d grupos\n", size, count)
		}
	} else {
		fmt.Println("     - N/A (No hay comunidades)")
	}

	// Sección Publicaciones
	fmt.Println("\n📊 Publicaciones:")
	fmt.Printf("   - Total de publicaciones: %d\n", stats.TotalPublicaciones)
	fmt.Printf("   - Publicaciones por usuario (promedio): %.2f\n", stats.PromedioPublicaciones)
	if stats.UsuarioMasActivoNombre != "" {
		fmt.Printf("   - Usuario más activo: %s (%d publicaciones)\n", stats.UsuarioMasActivoNombre, stats.UsuarioMasActivoPublicaciones)
	} else {
		fmt.Println("   - Usuario más activo: N/A (No hay publicaciones)")
	}

	// Sección Tags Populares
	fmt.Println("\n📊 Tags más populares:")
	if len(stats.TagsPopulares) > 0 {
		for i, tag := range stats.TagsPopulares {
			fmt.Printf("   %d. %s (%d publicaciones)\n", i+1, tag.Tag, tag.Count)
		}
	} else {
		fmt.Println("   - No hay tags registrados.")
	}
}

// Funcion para crear los datos de ejemplo para la demostracion.
func manejarDatosDeEjemplo(gu *usuarios.GestorDeUsuarios, gc *comunidades.GestorComunidades) {
	fmt.Println("\n===============================================================================")
	fmt.Println("CREACIÓN DE DATOS DE EJEMPLO")
	fmt.Println("===============================================================================")
	fmt.Println("\n📊 Creando datos de ejemplo...")

	// Resetear todos los gestores para asegurar un estado limpio
	gu.ResetUsers()
	gc.ResetComunidades()
	relaciones.ResetRelaciones()
	publicaciones.ResetPublicaciones()

	// Crear Usuarios (Basado en ejemplo_ejecucion.txt)
	users := make(map[string]*usuarios.Usuario)

	u1, _ := usuarios.Registrar(gu, "Alice Johnson", "alice@gmail.com", "AliceJ1", []string{"tecnologia", "ai", "programacion"})
	u2, _ := usuarios.Registrar(gu, "Bob Smith", "bob@gmail.com", "BobbS1", []string{"deportes", "fitness", "futbol"})
	u3, _ := usuarios.Registrar(gu, "Carol Davis", "carol@gmail.com", "CarolD1", []string{"diseño", "ui", "tecnologia"})
	u4, _ := usuarios.Registrar(gu, "David Wilson", "david@gmail.com", "DavidW1", []string{"ciencia", "fisica", "matematicas"})
	u5, _ := usuarios.Registrar(gu, "Emma Brown", "emma@gmail.com", "EmmaB1", []string{"arte", "musica", "fotografia"})
	u6, _ := usuarios.Registrar(gu, "Juan Pérez", "juan@gmail.com", "JuanP1", []string{"programacion", "java", "desarrollo"})

	users["Alice"] = u1
	users["Bob"] = u2
	users["Carol"] = u3
	users["David"] = u4
	users["Emma"] = u5
	users["Juan"] = u6

	fmt.Println("\n✅ Usuarios creados:")
	fmt.Printf("- %s (%s) - Intereses: %s\n", u1.ObtenerNombre(), u1.ObtenerEmail(), strings.Join(u1.ObtenerIntereses(), ", "))
	fmt.Printf("- %s (%s) - Intereses: %s\n", u2.ObtenerNombre(), u2.ObtenerEmail(), strings.Join(u2.ObtenerIntereses(), ", "))
	fmt.Printf("- %s (%s) - Intereses: %s\n", u3.ObtenerNombre(), u3.ObtenerEmail(), strings.Join(u3.ObtenerIntereses(), ", "))
	fmt.Printf("- %s (%s) - Intereses: %s\n", u4.ObtenerNombre(), u4.ObtenerEmail(), strings.Join(u4.ObtenerIntereses(), ", "))
	fmt.Printf("- %s (%s) - Intereses: %s\n", u5.ObtenerNombre(), u5.ObtenerEmail(), strings.Join(u5.ObtenerIntereses(), ", "))

	// Crear Relaciones
	relaciones.SeguirUsuario(u1, u2)
	relaciones.SeguirUsuario(u1, u3)
	relaciones.SeguirUsuario(u1, u4)

	relaciones.SeguirUsuario(u2, u1)
	relaciones.SeguirUsuario(u2, u5)

	relaciones.SeguirUsuario(u3, u1)
	relaciones.SeguirUsuario(u3, u4)

	relaciones.SeguirUsuario(u4, u3)
	relaciones.SeguirUsuario(u4, u5)

	relaciones.SeguirUsuario(u5, u2)
	relaciones.SeguirUsuario(u5, u1)

	fmt.Println("\n✅ Relaciones establecidas:")
	fmt.Println("- Alice sigue a Bob, Carol y David")
	fmt.Println("- Bob sigue a Alice y Emma")
	fmt.Println("- Carol sigue a Alice y David")
	fmt.Println("- David sigue a Carol y Emma")
	fmt.Println("- Emma sigue a Bob y Alice")

	// Crear Comunidades
	c1, _ := comunidades.CrearComunidad(u1, gc, "Tech Community", "Comunidad para entusiastas de la tecnología", []string{"tecnologia", "programacion", "algoritmos"})
	c2, _ := comunidades.CrearComunidad(u2, gc, "Sports Club", "Grupo para amantes del deporte y vida saludable", []string{"deportes", "fitness", "salud"})
	c3, _ := comunidades.CrearComunidad(u3, gc, "Design Hub", "Espacio para diseñadores y creativos", []string{"diseño", "ui", "creatividad"})
	c4, _ := comunidades.CrearComunidad(u4, gc, "Science Society", "Comunidad científica y académica", []string{"ciencia", "investigacion", "academico"})

	// Añadir miembros (para que los conteos coincidan)
	c1.AgregarMiembro(u3)
	c1.AgregarMiembro(u4)
	c1.AgregarMiembro(u5)
	c1.AgregarMiembro(u6) // 5 miembros

	c2.AgregarMiembro(u5) // 3 miembros

	c3.AgregarMiembro(u1)
	c3.AgregarMiembro(u4) // 4 miembros

	c4.AgregarMiembro(u5) // 3 miembros

	fmt.Println("\n✅ Comunidades creadas:")
	fmt.Printf("- %s (%d miembros)\n", c1.ObtenerNombreDeComunidad(), c1.ObtenerCantidadMiembros())
	fmt.Printf("- %s (%d miembros)\n", c2.ObtenerNombreDeComunidad(), c2.ObtenerCantidadMiembros())
	fmt.Printf("- %s (%d miembros)\n", c3.ObtenerNombreDeComunidad(), c3.ObtenerCantidadMiembros())
	fmt.Printf("- %s (%d miembros)\n", c4.ObtenerNombreDeComunidad(), c4.ObtenerCantidadMiembros())

	// Crear Publicaciones (15 publicaciones en total)

	// Alice (4 + 2 extra para llegar a 15)
	publicaciones.CrearPublicacion("Explorando las nuevas características de Go 1.21", "...", u1.ObtenerNombre(), []string{"go", "programacion", "desarrollo"})
	publicaciones.CrearPublicacion("Implementando algoritmos de IA con estructuras de datos eficientes", "...", u1.ObtenerNombre(), []string{"ai", "algoritmos"})
	publicaciones.CrearPublicacion("Tutorial: Union-Find en aplicaciones reales", "...", u1.ObtenerNombre(), []string{"algoritmos", "estructuras-datos"})
	publicaciones.CrearPublicacion("El futuro de la tecnología", "...", u1.ObtenerNombre(), []string{"tecnologia", "futuro"})
	publicaciones.CrearPublicacion("Avances en IA", "...", u1.ObtenerNombre(), []string{"ai", "tecnologia"})
	publicaciones.CrearPublicacion("Tendencias tecnológicas", "...", u1.ObtenerNombre(), []string{"tecnologia"})

	// Carol (2)
	publicaciones.CrearPublicacion("Diseño de interfaces para aplicaciones de programación", "...", u3.ObtenerNombre(), []string{"ui", "diseño", "programacion", "user-experience"})
	publicaciones.CrearPublicacion("Tips de diseño", "...", u3.ObtenerNombre(), []string{"diseño", "creatividad"})
	publicaciones.CrearPublicacion("Recomendaciones de UI/UX", "...", u3.ObtenerNombre(), []string{"ui", "diseño"})

	// David (1 + 1 extra)
	publicaciones.CrearPublicacion("Algoritmos de ordenamiento: análisis matemático", "...", u4.ObtenerNombre(), []string{"matematicas", "algoritmos", "programacion", "ciencia"})
	publicaciones.CrearPublicacion("Un poco de ciencia", "...", u4.ObtenerNombre(), []string{"ciencia", "fisica"})

	// Bob (1 + 1 extra)
	publicaciones.CrearPublicacion("Apps de fitness: programación para el deporte", "...", u2.ObtenerNombre(), []string{"deportes", "programacion", "aplicaciones", "salud"})
	publicaciones.CrearPublicacion("Últimas noticias de futbol", "...", u2.ObtenerNombre(), []string{"futbol", "deportes"})
	publicaciones.CrearPublicacion("Otro post de Bob", "...", u2.ObtenerNombre(), []string{"fitness"})

	// Emma (1)
	publicaciones.CrearPublicacion("Música clásica vs moderna", "...", u5.ObtenerNombre(), []string{"musica", "arte"})

	fmt.Println("\n✅ Publicaciones creadas:")
	fmt.Printf("- %d publicaciones distribuidas entre usuarios\n", len(publicaciones.ListarPublicaciones()))
	fmt.Println("- Tags: tecnologia, deportes, diseño, ciencia, programacion, ai (y otros)")

	fmt.Println("\n¡Datos de ejemplo creados exitosamente!")
}

// --- FUNCIONES PARA EL MENU DE USUARIO AUTENTICADO ---

// Funcion para mostrar la informacion del perfil del usuario
func manejarVerPerfil(usuario *usuarios.Usuario, gc *comunidades.GestorComunidades) {
	fmt.Println("\n===============================================================================")
	fmt.Println("VER MI PERFIL")
	fmt.Println("===============================================================================")

	// Información Personal
	fmt.Println("\n👤 Información Personal:")
	fmt.Printf("   ID: %d\n", usuario.ObtenerID())
	fmt.Printf("   Nombre: %s\n", usuario.ObtenerNombre())
	fmt.Printf("   Email: %s\n", usuario.ObtenerEmail())
	fmt.Printf("   Estado: %s\n", func() string {
		if usuario.ObtenerEstado() {
			return "Activo"
		}
		return "Inactivo"
	}())

	// Intereses
	fmt.Println("\n🎯 Intereses:")
	for _, i := range usuario.ObtenerIntereses() {
		fmt.Printf("   - %s\n", i)
	}

	// Estadísticas Sociales y Comunidades
	seguidos := relaciones.CantidadSeguidos(usuario)
	seguidores := relaciones.CantidadSeguidores(usuario)

	comunidadesCount := 0 //Variable para contar las cantidad de comunidades a la que perteneceel usuario

	// Contar las comunidades a las que pertenece el usuario
	for _, c := range gc.ObtenerTodasComunidades() {
		if c.EsMiembro(usuario) {
			comunidadesCount++
		}
	}

	// Conteo de publicaciones
	publicacionesCount := 0
	publicacionesUsuario := make([]*publicaciones.Publicacion, 0)
	for _, p := range publicaciones.ListarPublicaciones() {
		if p.Autor == usuario.ObtenerNombre() {
			publicacionesCount++
			publicacionesUsuario = append(publicacionesUsuario, p)
		}
	}

	fmt.Println("\n📊 Estadísticas:")
	fmt.Printf("   - Siguiendo a: %d usuarios\n", seguidos)
	fmt.Printf("   - Seguidores: %d usuarios\n", seguidores)
	fmt.Printf("   - Comunidades: %d\n", comunidadesCount)
	fmt.Printf("   - Publicaciones: %d\n", publicacionesCount)

	// Últimas Publicaciones (Máx. 3)
	fmt.Println("\n📝 Últimas publicaciones:")

	if publicacionesCount == 0 {
		fmt.Println("   - No tienes publicaciones.")
		return
	}

	// Invertir el slice para obtener las más recientes primero (las publicaciones se añaden al final)
	for i, j := 0, len(publicacionesUsuario)-1; i < j; i, j = i+1, j-1 {
		publicacionesUsuario[i], publicacionesUsuario[j] = publicacionesUsuario[j], publicacionesUsuario[i]
	}

	maxDisplay := 3
	if publicacionesCount < maxDisplay {
		maxDisplay = publicacionesCount
	}

	for i := 0; i < maxDisplay; i++ {
		p := publicacionesUsuario[i]
		fmt.Printf("   %d. \"%s...\" (Tags: %s)\n", i+1, p.Titulo, strings.Join(p.Tags, ", "))
	}
}

// --- Menu para gestionar relaciones ---

// menuGestionRelaciones maneja el sub-menú de relaciones.
func menuGestionRelaciones(usuario *usuarios.Usuario, gu *usuarios.GestorDeUsuarios) {
	for {
		fmt.Println("\n===============================================================================")
		fmt.Println("GESTIÓN DE RELACIONES")
		fmt.Println("===============================================================================")
		fmt.Println("1. Ver usuarios que sigo")
		fmt.Println("2. Ver mis seguidores")
		fmt.Println("3. Ver seguimiento mutuo")
		fmt.Println("4. Seguir usuario")
		fmt.Println("5. Dejar de seguir usuario")
		fmt.Println("6. Volver al menú principal")

		fmt.Print("\nSelecciona una opción: ")
		opcionStr := leerOpcion()
		opcion, err := strconv.Atoi(opcionStr)

		if err != nil {
			fmt.Println("\n❌ Error: Opción no válida. Ingresa un número.")
			pausar()
			continue
		}

		switch opcion {
		case 1:
			manejarVerSeguidos(usuario, gu)
			pausar()
		case 2:
			manejarVerSeguidores(usuario, gu)
			pausar()
		case 3:
			manejarVerSeguimientoMutuo(usuario, gu)
			pausar()
		case 4:
			manejarSeguirUsuario(usuario, gu)
			pausar()
		case 5:
			manejarDejarDeSeguir(usuario, gu)
			pausar()
		case 6:
			fmt.Println("\nVolviendo al menú de usuario...")
			return
		default:
			fmt.Println("\n❌ Opción no reconocida. Intenta de nuevo.")
			pausar()
		}
	}
}

// manejarVerSeguidos implementa la Opción 1 del sub-menú.
func manejarVerSeguidos(usuario *usuarios.Usuario, gu *usuarios.GestorDeUsuarios) {
	fmt.Println("\n=== USUARIOS QUE SIGO ===")

	seguidosIDs := relaciones.ObtenerSeguidos(usuario)

	if len(seguidosIDs) == 0 {
		fmt.Println("\n👉 No sigues a ningún usuario.")
		return
	}

	fmt.Printf("\n👥 Estás siguiendo a %d usuarios:\n\n", len(seguidosIDs))

	for i, id := range seguidosIDs {
		seguido, err := gu.ObtenerUsuarioPorID(id)
		if err == nil {
			fmt.Printf("%d. %s (%s)\n", i+1, seguido.ObtenerNombre(), seguido.ObtenerEmail())
			fmt.Printf("   Intereses: %s\n", strings.Join(seguido.ObtenerIntereses(), ", "))
			fmt.Printf("   Estado: %s\n", func() string {
				if seguido.ObtenerEstado() {
					return "Activo"
				}
				return "Inactivo"
			}())
		}
	}
}

// manejarVerSeguidores implementa la Opción 2 del sub-menú.
func manejarVerSeguidores(usuario *usuarios.Usuario, gu *usuarios.GestorDeUsuarios) {
	fmt.Println("\n=== MIS SEGUIDORES ===")

	seguidoresIDs := relaciones.ObtenerSeguidores(usuario)

	if len(seguidoresIDs) == 0 {
		fmt.Println("\n👉 No tienes seguidores.")
		return
	}

	fmt.Printf("\n👥 Te siguen %d usuarios:\n\n", len(seguidoresIDs))

	for i, id := range seguidoresIDs {
		seguidor, err := gu.ObtenerUsuarioPorID(id)
		if err == nil {
			fmt.Printf("%d. %s (%s)\n", i+1, seguidor.ObtenerNombre(), seguidor.ObtenerEmail())
			fmt.Printf("   Intereses: %s\n", strings.Join(seguidor.ObtenerIntereses(), ", "))
			fmt.Printf("   Estado: %s\n", func() string {
				if seguidor.ObtenerEstado() {
					return "Activo"
				}
				return "Inactivo"
			}())
		}
	}
}

// manejarVerSeguimientoMutuo implementa la Opción 3 del sub-menú.
func manejarVerSeguimientoMutuo(usuario *usuarios.Usuario, gu *usuarios.GestorDeUsuarios) {
	fmt.Println("\n=== SEGUIMIENTO MUTUO (AMIGOS) ===")

	amigosIDs := relaciones.ObtenerAmigosMutuos(usuario)

	if len(amigosIDs) == 0 {
		fmt.Println("\n👉 No tienes seguimiento mutuo con ningún usuario.")
		return
	}

	fmt.Printf("\n🤝 Tienes seguimiento mutuo con %d usuarios:\n\n", len(amigosIDs))

	for i, id := range amigosIDs {
		amigo, err := gu.ObtenerUsuarioPorID(id)
		if err == nil {
			fmt.Printf("%d. %s (%s)\n", i+1, amigo.ObtenerNombre(), amigo.ObtenerEmail())
		}
	}
}

// manejarSeguirUsuario implementa la Opción 4 del sub-menú.
func manejarSeguirUsuario(seguidor *usuarios.Usuario, gu *usuarios.GestorDeUsuarios) {
	fmt.Println("\n=== SEGUIR USUARIO ===")

	// Listar usuarios disponibles para seguir
	fmt.Println("\nUsuarios disponibles para seguir (todos los usuarios activos):")

	usuariosDisponibles := gu.UsuariosActivos()

	// Filtra los usuarios que ya sigue y a sí mismo.
	seguidosIDs := make(map[int]bool)
	for _, id := range relaciones.ObtenerSeguidos(seguidor) {
		seguidosIDs[id] = true
	}

	usuariosParaSeguir := make(map[int]*usuarios.Usuario)

	for id, u := range usuariosDisponibles {
		if id != seguidor.ObtenerID() && !seguidosIDs[id] {
			usuariosParaSeguir[id] = u
			fmt.Printf("\nID: %d | %s (%s)\n", u.ObtenerID(), u.ObtenerNombre(), u.ObtenerEmail())
			fmt.Printf("Intereses: %s\n", strings.Join(u.ObtenerIntereses(), ", "))
		}
	}

	if len(usuariosParaSeguir) == 0 {
		fmt.Println("\nTodos los usuarios disponibles ya son seguidos o no hay otros usuarios.")
		return
	}

	// Solicitar ID
	fmt.Print("\nIngrese el ID del usuario a seguir: ")
	idStr := leerOpcion()
	idSeguido, err := strconv.Atoi(idStr)

	if err != nil {
		fmt.Println("\n❌ Error: ID no válido.")
		return
	}

	seguido, err := gu.ObtenerUsuarioPorID(idSeguido)
	if err != nil {
		fmt.Println("\n❌ Error: Usuario con ese ID no encontrado.")
		return
	}

	// Ejecutar el seguimiento
	err = relaciones.SeguirUsuario(seguidor, seguido)

	if err != nil {
		fmt.Printf("\n❌ Error al intentar seguir: %v\n", err)
	} else {
		fmt.Printf("\n✅ Ahora sigues a %s\n", seguido.ObtenerNombre())
	}
}

// manejarDejarDeSeguir implementa la Opción 5 del sub-menú.
func manejarDejarDeSeguir(seguidor *usuarios.Usuario, gu *usuarios.GestorDeUsuarios) {
	fmt.Println("\n=== DEJAR DE SEGUIR USUARIO ===")

	seguidosIDs := relaciones.ObtenerSeguidos(seguidor)

	if len(seguidosIDs) == 0 {
		fmt.Println("\n👉 No sigues a ningún usuario.")
		return
	}

	// Listar seguidos
	fmt.Printf("\nActualmente sigues a %d usuarios:\n\n", len(seguidosIDs))

	for i, id := range seguidosIDs {
		u, err := gu.ObtenerUsuarioPorID(id)
		if err == nil {
			fmt.Printf("%d. ID: %d | %s (%s)\n", i+1, u.ObtenerID(), u.ObtenerNombre(), u.ObtenerEmail())
		}
	}

	// Solicitar ID
	fmt.Print("\nIngrese el ID del usuario que desea dejar de seguir: ")
	idStr := leerOpcion()
	idSeguido, err := strconv.Atoi(idStr)

	if err != nil {
		fmt.Println("\n❌ Error: ID no válido.")
		return
	}

	seguido, err := gu.ObtenerUsuarioPorID(idSeguido)
	if err != nil {
		fmt.Println("\n❌ Error: Usuario con ese ID no encontrado.")
		return
	}

	// Ejecutar la acción
	err = relaciones.DejarDeSeguir(seguidor, seguido)

	if err != nil {
		fmt.Printf("\n❌ Error al intentar dejar de seguir: %v\n", err)
	} else {
		fmt.Printf("\n✅ Has dejado de seguir a %s\n", seguido.ObtenerNombre())
	}
}

// --- Menu de gestion de comunidades ---

// menuGestionComunidades maneja el sub-menú de comunidades.
func menuGestionComunidades(usuario *usuarios.Usuario, gu *usuarios.GestorDeUsuarios, gc *comunidades.GestorComunidades) {
	for {
		fmt.Println("\n===============================================================================")
		fmt.Println("GESTIÓN DE COMUNIDADES")
		fmt.Println("===============================================================================")
		fmt.Println("1. Ver mis comunidades")
		fmt.Println("2. Explorar comunidades")
		fmt.Println("3. Crear nueva comunidad")
		fmt.Println("4. Unirse a comunidad")
		fmt.Println("5. Abandonar comunidad")
		fmt.Println("6- Fusionar Comunidades")
		fmt.Println("7. Volver al menú principal")

		fmt.Print("\nSelecciona una opción: ")
		opcionStr := leerOpcion()
		opcion, err := strconv.Atoi(opcionStr)

		if err != nil {
			fmt.Println("\n❌ Error: Opción no válida. Ingresa un número.")
			pausar()
			continue
		}

		switch opcion {
		case 1:
			manejarVerMisComunidades(usuario, gc)
			pausar()
		case 2:
			manejarExplorarComunidades(gc)
			pausar()
		case 3:
			manejarCrearComunidad(usuario, gc)
			pausar()
		case 4:
			manejarUnirseAComunidad(usuario, gc)
			pausar()
		case 5:
			manejarAbandonarComunidad(usuario, gc)
			pausar()
		case 6:
			manejarFusionComunidades(usuario, gu, gc)
			pausar()
		case 7:
			fmt.Println("\nVolviendo al menú de usuario...")
			return
		default:
			fmt.Println("\n❌ Opción no reconocida. Intenta de nuevo.")
			pausar()
		}
	}
}

// manejarVerMisComunidades implementa la Opción 1 del sub-menú de comunidades.
func manejarVerMisComunidades(usuario *usuarios.Usuario, gc *comunidades.GestorComunidades) {
	fmt.Println("\n=== MIS COMUNIDADES ===")

	misComunidades := make([]*comunidades.Comunidad, 0)
	for _, c := range gc.ObtenerTodasComunidades() {
		if c.EsMiembro(usuario) {
			misComunidades = append(misComunidades, c)
		}
	}

	if len(misComunidades) == 0 {
		fmt.Println("\n👉 No eres miembro de ninguna comunidad.")
		return
	}

	fmt.Printf("\n🏘️ Eres miembro de %d comunidades:\n\n", len(misComunidades))

	for i, c := range misComunidades {
		fmt.Printf("%d. %s (ID: %d)\n", i+1, c.ObtenerNombreDeComunidad(), c.ObtenerIdDeComunidad())
		fmt.Printf("   Miembros: %d\n", c.ObtenerCantidadMiembros())
		fmt.Printf("   Tags: %s\n", strings.Join(c.ObtenerIntereses(), ", "))
	}
}

// manejarExplorarComunidades implementa la Opción 2 del sub-menú de comunidades.
func manejarExplorarComunidades(gc *comunidades.GestorComunidades) {
	fmt.Println("\n=== EXPLORAR COMUNIDADES ===")

	comunidadesMap := gc.ObtenerTodasComunidades()

	if len(comunidadesMap) == 0 {
		fmt.Println("\n👉 No hay comunidades registradas en el sistema.")
		return
	}

	fmt.Println("\n🏘️ Comunidades disponibles:")

	i := 1
	for _, c := range comunidadesMap {
		fmt.Printf("\n%d. %s\n", i, c.ObtenerNombreDeComunidad())
		fmt.Printf("   Categoría: %s\n", c.ObtenerDescripcionComunidad())
		fmt.Printf("   Miembros: %d\n", c.ObtenerCantidadMiembros())
		fmt.Printf("   Tags: %s\n", strings.Join(c.ObtenerIntereses(), ", "))
		fmt.Printf("   Descripción: %s\n", c.ObtenerDescripcionComunidad())
		i++
	}
}

// manejarCrearComunidad implementa la Opción 3 del sub-menú de comunidades.
func manejarCrearComunidad(creador *usuarios.Usuario, gc *comunidades.GestorComunidades) {
	fmt.Println("\n=== CREAR NUEVA COMUNIDAD ===")

	fmt.Print("\nIngrese el nombre de la comunidad: ")
	nombre := leerOpcion()

	fmt.Print("Ingrese la categoría/descripción: ")
	descripcion := leerOpcion()

	fmt.Print("Ingrese los tags (separados por comas): ")
	tagsStr := leerOpcion()

	var tags []string
	if tagsStr != "" {
		tags = strings.Split(tagsStr, ",")
		for i, v := range tags {
			tags[i] = strings.TrimSpace(v)
		}
	}

	nuevaComunidad, err := comunidades.CrearComunidad(creador, gc, nombre, descripcion, tags)

	if err != nil {
		fmt.Printf("\n❌ Error al crear comunidad: %v\n", err)
		return
	}

	fmt.Println("\n✅ Comunidad creada exitosamente!")
	fmt.Printf("ID: %d\n", nuevaComunidad.ObtenerIdDeComunidad())
	fmt.Printf("   Nombre: %s\n", nuevaComunidad.ObtenerNombreDeComunidad())
	fmt.Printf("   Categoría: %s\n", nuevaComunidad.ObtenerDescripcionComunidad())
	fmt.Printf("   Creador: %s\n", creador.ObtenerNombre())
	fmt.Printf("   Miembros: %d (tú)\n", nuevaComunidad.ObtenerCantidadMiembros())
}

// manejarUnirseAComunidad implementa la Opción 4 del sub-menú de comunidades.
func manejarUnirseAComunidad(usuario *usuarios.Usuario, gc *comunidades.GestorComunidades) {
	fmt.Println("\n=== UNIRSE A COMUNIDAD ===")

	manejarExplorarComunidades(gc)

	fmt.Print("\nIngrese el ID de la comunidad a la que desea unirse: ")
	idStr := leerOpcion()
	idComunidad, err := strconv.Atoi(idStr)

	if err != nil {
		fmt.Println("\n❌ Error: ID de comunidad no válido.")
		return
	}

	err = gc.UnirseAComunidad(usuario, idComunidad)

	if err != nil {
		fmt.Printf("\n❌ Error al unirse a la comunidad: %v\n", err)
		return
	}

	comunidad, _ := gc.BuscarComunidad(idComunidad)
	fmt.Printf("\n✅ Te has unido a la comunidad '%s' exitosamente.\n", comunidad.ObtenerNombreDeComunidad())
}

// manejarAbandonarComunidad implementa la Opción 5 del sub-menú de comunidades.
func manejarAbandonarComunidad(usuario *usuarios.Usuario, gc *comunidades.GestorComunidades) {
	fmt.Println("\n=== ABANDONAR COMUNIDAD ===")

	misComunidades := make(map[int]string)
	for _, c := range gc.ObtenerTodasComunidades() {
		if c.EsMiembro(usuario) {
			misComunidades[c.ObtenerIdDeComunidad()] = c.ObtenerNombreDeComunidad()
		}
	}

	if len(misComunidades) == 0 {
		fmt.Println("\n👉 No eres miembro de ninguna comunidad para abandonar.")
		return
	}

	fmt.Println("\nComunidades a las que perteneces:")
	for id, nombre := range misComunidades {
		fmt.Printf("ID: %d | Nombre: %s\n", id, nombre)
	}

	fmt.Print("\nIngrese el ID de la comunidad que desea abandonar: ")
	idStr := leerOpcion()
	idComunidad, err := strconv.Atoi(idStr)

	if err != nil {
		fmt.Println("\n❌ Error: ID de comunidad no válido.")
		return
	}

	if _, existe := misComunidades[idComunidad]; !existe {
		fmt.Println("\n❌ Error: No eres miembro de la comunidad con ese ID.")
		return
	}

	err = gc.EliminarMiembro(idComunidad, usuario.ObtenerID())

	if err != nil {
		fmt.Printf("\n❌ Error al intentar abandonar la comunidad: %v\n", err)
		return
	}

	fmt.Printf("\n✅ Has abandonado la comunidad '%s' exitosamente.\n", misComunidades[idComunidad])
}

// manejarFusionComunidades permite a un administrador fusionar dos comunidades (una suya con cualquier otra).
func manejarFusionComunidades(usuario *usuarios.Usuario, gu *usuarios.GestorDeUsuarios, gc *comunidades.GestorComunidades) {
	fmt.Println("\n===============================================================================")
	fmt.Println("FUSIONAR COMUNIDADES")
	fmt.Println("===============================================================================")

	// 1. Obtener las comunidades administradas por el usuario (las que tiene derecho a sacrificar)
	comunidadesOrigenDisponibles := make(map[int]*comunidades.Comunidad)
	i := 1
	fmt.Println("\nComunidades que administras y pueden ser ORIGEN de la fusión:")
	for _, c := range gc.ObtenerTodasComunidades() {
		// Buscamos si es admin
		admins, err := c.ObtenerAdminsDeComunidad(gu)
		esAdmin := false
		if err == nil {
			for _, admin := range admins {
				if admin.ObtenerID() == usuario.ObtenerID() {
					esAdmin = true
					break
				}
			}
		}

		if esAdmin {
			fmt.Printf("   %d. [%d] %s (Miembros: %d)\n", i, c.ObtenerIdDeComunidad(), c.ObtenerNombreDeComunidad(), c.ObtenerCantidadMiembros())
			comunidadesOrigenDisponibles[i] = c
			i++
		}
	}

	if len(comunidadesOrigenDisponibles) == 0 {
		fmt.Println("\n❌ No administras ninguna comunidad para iniciar la fusión (Origen).")
		return
	}

	// 2. Selección de la Comunidad de Origen (la que se disuelve, ID B)
	var origenComunidad *comunidades.Comunidad
	var opcionOrigen int

	for origenComunidad == nil {
		fmt.Print("\nElige el NÚMERO de tu comunidad de ORIGEN (la que será absorbida): ")
		input := leerOpcion()
		opcionOrigen, _ = strconv.Atoi(input)

		if c, ok := comunidadesOrigenDisponibles[opcionOrigen]; ok {
			origenComunidad = c
		} else {
			fmt.Println("❌ Opción inválida. Inténtalo de nuevo.")
		}
	}

	// 3. Listar TODAS las comunidades como DESTINO
	fmt.Println("\nComunidades disponibles como DESTINO (la que absorberá los datos):")

	comunidadesDestino := make(map[int]*comunidades.Comunidad)
	j := 1
	for _, c := range gc.ObtenerTodasComunidades() {
		if c.ObtenerIdDeComunidad() != origenComunidad.ObtenerIdDeComunidad() {
			fmt.Printf("   %d. [%d] %s (Miembros: %d)\n", j, c.ObtenerIdDeComunidad(), c.ObtenerNombreDeComunidad(), c.ObtenerCantidadMiembros())
			comunidadesDestino[j] = c
			j++
		}
	}

	if len(comunidadesDestino) == 0 {
		fmt.Println("\n❌ No hay otras comunidades para fusionar.")
		return
	}

	// 4. Selección de la Comunidad Destino (la que absorbe, ID A)
	var destinoComunidad *comunidades.Comunidad
	var opcionDestino int

	for destinoComunidad == nil {
		fmt.Print("Elige el NÚMERO de la comunidad DESTINO (la que absorbe): ")
		input := leerOpcion()
		opcionDestino, _ = strconv.Atoi(input)

		if c, ok := comunidadesDestino[opcionDestino]; ok {
			destinoComunidad = c
		} else {
			fmt.Println("❌ Opción inválida. Inténtalo de nuevo.")
		}
	}

	// IDs finales (idA = Destino, idB = Origen)
	idA := destinoComunidad.ObtenerIdDeComunidad()
	idB := origenComunidad.ObtenerIdDeComunidad()

	fmt.Printf("\n⚠️  CONFIRMACIÓN: Fusión de '%s' (se elimina) en '%s' (persiste).\n", origenComunidad.ObtenerNombreDeComunidad(), destinoComunidad.ObtenerNombreDeComunidad())
	fmt.Print("   Escribe 'FUSIONAR' para confirmar: ")
	confirmacion := leerOpcion()

	if confirmacion != "FUSIONAR" {
		fmt.Println("\n🚫 Fusión cancelada por el usuario.")
		return
	}

	// 5. Ejecutar la Fusión (usando la función de tu GestorComunidades: FusionarComunidades(idA, idB))
	err := gc.FusionarComunidades(idA, idB)

	if err != nil {
		fmt.Printf("\n❌ Error al intentar fusionar las comunidades: %v\n", err)
	} else {
		fmt.Printf("\n✅ Fusión exitosa. La comunidad '%s' ha absorbido los datos de '%s'.\n", destinoComunidad.ObtenerNombreDeComunidad(), origenComunidad.ObtenerNombreDeComunidad())
		fmt.Println("   La comunidad de origen ha sido eliminada del sistema.")
	}
}

// --- Menu de gestion de publicaciones ---

// menuGestionPublicaciones maneja el sub-menú de publicaciones.
func menuGestionPublicaciones(usuario *usuarios.Usuario, gu *usuarios.GestorDeUsuarios, gc *comunidades.GestorComunidades) {
	for {
		fmt.Println("\n===============================================================================")
		fmt.Println("GESTIÓN DE PUBLICACIONES")
		fmt.Println("===============================================================================")
		fmt.Println("1. Ver mis publicaciones")
		fmt.Println("2. Crear nueva publicación")
		fmt.Println("3. Ver feed personalizado")
		fmt.Println("4. Ver publicaciones por tag")
		fmt.Println("5. Volver al menú principal")

		fmt.Print("\nSelecciona una opción: ")
		opcionStr := leerOpcion()
		opcion, err := strconv.Atoi(opcionStr)

		if err != nil {
			fmt.Println("\n❌ Error: Opción no válida. Ingresa un número.")
			pausar()
			continue
		}

		switch opcion {
		case 1:
			manejarVerMisPublicaciones(usuario)
			pausar()
		case 2:
			manejarCrearNuevaPublicacion(usuario)
			pausar()
		case 3:
			manejarVerFeedPersonalizado(usuario, gu, gc)
			pausar()
		case 4:
			manejarVerPublicacionesPorTag()
			pausar()
		case 5:
			fmt.Println("\nVolviendo al menú de usuario...")
			return
		default:
			fmt.Println("\n❌ Opción no reconocida. Intenta de nuevo.")
			pausar()
		}
	}
}

// manejarVerMisPublicaciones implementa la Opción 1 del sub-menú de publicaciones.
func manejarVerMisPublicaciones(usuario *usuarios.Usuario) {
	fmt.Println("\n=== MIS PUBLICACIONES ===")

	misPublicaciones := make([]*publicaciones.Publicacion, 0)
	for _, p := range publicaciones.ListarPublicaciones() {
		if p.Autor == usuario.ObtenerNombre() {
			misPublicaciones = append(misPublicaciones, p)
		}
	}

	if len(misPublicaciones) == 0 {
		fmt.Println("\n👉 No has realizado ninguna publicación.")
		return
	}

	fmt.Printf("\n📝 Tienes %d publicaciones:\n\n", len(misPublicaciones))

	for i := len(misPublicaciones) - 1; i >= 0; i-- {
		p := misPublicaciones[i]
		fmt.Printf("ID: %d | Título: %s\n", p.ID, p.Titulo)
		fmt.Printf("   Contenido: %.40s...\n", p.Contenido)
		fmt.Printf("   Tags: %s\n", strings.Join(p.Tags, ", "))
		fmt.Printf("   Fecha: %s\n", p.Fecha.Format("02-01-2006 15:04"))
	}
}

// manejarCrearNuevaPublicacion implementa la Opción 2 del sub-menú de publicaciones.
func manejarCrearNuevaPublicacion(usuario *usuarios.Usuario) {
	fmt.Println("\n=== CREAR NUEVA PUBLICACIÓN ===")

	fmt.Print("\nIngrese el título de la publicación: ")
	titulo := leerOpcion()

	fmt.Print("Ingrese el contenido de la publicación: ")
	contenido := leerOpcion()

	fmt.Print("Ingrese los tags (separados por comas): ")
	tagsStr := leerOpcion()

	var tags []string
	if tagsStr != "" {
		tags = strings.Split(tagsStr, ",")
		for i, v := range tags {
			tags[i] = strings.TrimSpace(v)
		}
	}

	// Usamos el nombre del usuario como el autor
	publicacion, err := publicaciones.CrearPublicacion(titulo, contenido, usuario.ObtenerNombre(), tags)

	if err != nil {
		fmt.Printf("\n❌ Error al crear publicación: %v\n", err)
		return
	}

	fmt.Println("\n✅ Publicación creada exitosamente!")
	fmt.Printf("ID: %d\n", publicacion.ID)
	fmt.Printf("   Contenido: \"%.40s\"\n", publicacion.Contenido)
	fmt.Printf("   Tags: %s\n", strings.Join(publicacion.Tags, ", "))
	fmt.Printf("   Fecha: %s\n", publicacion.Fecha.Format("02-01-2006 15:04"))
}

// manejaVerFeedPersonalizado implementa la Opción 4 del sub-menú de publicaciones.
func manejarVerFeedPersonalizado(usuario *usuarios.Usuario, gu *usuarios.GestorDeUsuarios, gc *comunidades.GestorComunidades) {
	fmt.Println("\n===============================================================================")
	fmt.Println("VER FEED PERSONALIZADO")
	fmt.Println("===============================================================================")

	// Utilizamos un mapa para almacenar publicaciones únicas por ID.
	feedPublicacionesUnicas := make(map[int]*publicaciones.Publicacion)

	// Publicaciones de Usuarios Seguidos
	seguidosIDs := relaciones.ObtenerSeguidos(usuario)
	seguidosNombres := make(map[string]bool)

	for _, id := range seguidosIDs {
		u, err := gu.ObtenerUsuarioPorID(id)
		if err == nil {
			seguidosNombres[u.ObtenerNombre()] = true
		}
	}

	publicacionesSeguidos := publicaciones.ObtenerPublicacionesPorAutores(seguidosNombres)
	for _, p := range publicacionesSeguidos {
		feedPublicacionesUnicas[p.ID] = p
	}

	// Publicaciones de Comunidades

	// Obtenemos las comunidades del usuario. Asumo que ObtenerComunidadesDeUsuario está implementado en GestorComunidades.
	misComunidades := gc.ObtenerComunidadesDeUsuario(usuario)

	for _, c := range misComunidades {
		feedComunidad := c.ObtenerFeedDeLaComunidad()
		for _, p := range feedComunidad {
			// Agregamos las publicaciones, el mapa se encarga de la unicidad
			feedPublicacionesUnicas[p.ID] = p
		}
	}

	// Consolidar y Ordenar
	var feedFinal []*publicaciones.Publicacion
	for _, p := range feedPublicacionesUnicas {
		feedFinal = append(feedFinal, p)
	}

	// Ordenar por fecha (más reciente primero).
	sort.Slice(feedFinal, func(i, j int) bool {
		return feedFinal[i].Fecha.After(feedFinal[j].Fecha)
	})

	// Mostrar Resultados

	fmt.Printf("\n📝 Tu feed personalizado contiene %d publicaciones (de seguidos y comunidades):\n\n", len(feedFinal))

	if len(feedFinal) == 0 {
		fmt.Println("👉 Tu feed está vacío. Sigue a más usuarios o únete a más comunidades.")
		return
	}

	for i, p := range feedFinal {
		fmt.Printf("%d. [%s] - \"%s\"\n", i+1, p.Autor, p.Titulo)
		fmt.Printf("   Contenido: %.60s...\n", p.Contenido)
		fmt.Printf("   Tags: %s\n", strings.Join(p.Tags, ", "))
		fmt.Printf("   Fecha: %s\n", p.Fecha.Format("02-01-2006 15:04"))
	}
}

// manejarVerPublicacionesPorTag implementa la Opción 5 del sub-menú de publicaciones.
func manejarVerPublicacionesPorTag() {
	fmt.Println("\n=== BUSCAR PUBLICACIONES POR TAG ===")

	// Mostrar tags populares para guiar al usuario
	fmt.Println("\nTags más populares:")
	tagsPopulares := publicaciones.TagsMasPopulares(5)

	if len(tagsPopulares) == 0 {
		fmt.Println("👉 No hay tags registrados.")
	} else {
		for i, tr := range tagsPopulares {
			fmt.Printf("%d. %s (%d publicaciones)\n", i+1, tr.Tag, tr.Count)
		}
	}

	// Solicitar tag a buscar
	fmt.Print("\nIngrese el tag a buscar: ")
	tagBuscado := leerOpcion()

	if tagBuscado == "" {
		fmt.Println("\n❌ Error: El tag no puede estar vacío.")
		return
	}

	//Obtener y mostrar resultados
	resultados, err := publicaciones.ObtenerPublicacionesPorTag(tagBuscado)

	if err != nil {
		fmt.Printf("\n❌ Error: %v\n", err)
		return
	}

	fmt.Printf("\n=== PUBLICACIONES CON TAG \"%s\" ===\n", tagBuscado)
	fmt.Printf("\n📝 Se encontraron %d publicaciones:\n\n", len(resultados))

	for i, p := range resultados {
		fmt.Printf("%d. [%s] - \"%s\"\n", i+1, p.Autor, p.Titulo)
		fmt.Printf("   Tags: %s\n", strings.Join(p.Tags, ", "))
		fmt.Printf("   Fecha: %s\n", p.Fecha.Format("02-01-2006 15:04"))
	}
}

const LIMITE_RECOMENDACIONES = 5 // Constantes para el límite de recomendaciones (simulando el ejemplo de ejecución)

// manejarVerRecomendaciones implementa la Opción 5 del menú de usuario.
func manejarVerRecomendaciones(usuario *usuarios.Usuario, gu *usuarios.GestorDeUsuarios, gc *comunidades.GestorComunidades) {
	fmt.Println("\n===============================================================================")
	fmt.Println("VER RECOMENDACIONES")
	fmt.Println("===============================================================================")

	fmt.Println("\n=== RECOMENDACIONES PERSONALIZADAS ===")

	//Recomendación de Usuarios
	fmt.Println("\n👥 USUARIOS RECOMENDADOS:")

	// Llamamos a la función de recomendación de usuarios
	usuariosRec := recomendaciones.RecomendarUsuarios(usuario, gu, LIMITE_RECOMENDACIONES)

	if len(usuariosRec) == 0 {
		fmt.Println("👉 No se encontraron usuarios para recomendar.")
	} else {
		for i, rec := range usuariosRec {
			u := rec.ObtenerUsuario()
			puntuacionPorc := int(rec.ObtenerPuntuacion() * 100)

			fmt.Printf("%d. %s (%s) - Puntuación: %d%%\n",
				i+1, u.ObtenerNombre(), u.ObtenerEmail(), puntuacionPorc)

			fmt.Printf("   Motivo: %s\n", rec.ObtenerRazon())
		}
	}

	// Recomendación de Comunidades/Grupos
	fmt.Println("\n🏘️ COMUNIDADES RECOMENDADAS:")

	// Llamamos a la función de recomendación de grupos
	gruposRec := recomendaciones.RecomendarGrupos(usuario, gc, LIMITE_RECOMENDACIONES)

	if len(gruposRec) == 0 {
		fmt.Println("👉 No se encontraron comunidades para recomendar.")
	} else {
		for i, rec := range gruposRec {
			c := rec.ObtenerComunidad()
			puntuacionPorc := int(rec.ObtenerPuntuacionDeComunidad() * 100)

			fmt.Printf("%d. %s (ID: %d) - Compatibilidad: %d%%\n",
				i+1, c.ObtenerNombreDeComunidad(), c.ObtenerIdDeComunidad(), puntuacionPorc)

			fmt.Printf("   Motivo: %s\n", rec.ObtenerRazonDeComunidad())
			fmt.Printf("   Miembros actuales: %d\n", c.ObtenerCantidadMiembros())
		}
	}

	// Recomendación de Publicaciones (Tags)
	fmt.Println("\n📝 PUBLICACIONES RECOMENDADAS (Basado en tus intereses):")

	interesesUsuario := usuario.ObtenerIntereses()
	if len(interesesUsuario) == 0 {
		fmt.Println("👉 Agrega intereses a tu perfil para recibir recomendaciones de publicaciones.")
		return
	}

	// Tomamos el interés con más peso (el primero en el slice, o el que tenga mayor presencia en la red)
	// Para simplificar, tomamos el primer interés
	tagPrincipal := interesesUsuario[0]
	publicacionesTag, err := publicaciones.ObtenerPublicacionesPorTag(tagPrincipal)

	if err == nil && len(publicacionesTag) > 0 {
		fmt.Printf("Publicaciones encontradas con el Tag: \"%s\"\n", tagPrincipal)

		count := 0
		// Mostrar las 3 publicaciones más recientes que coincidan
		for i := len(publicacionesTag) - 1; i >= 0 && count < 3; i-- {
			p := publicacionesTag[i]
			fmt.Printf("- [%s] \"%s...\"\n", p.Autor, p.Titulo)
			// Mostrar otros tags coincidentes para dar contexto
			fmt.Printf("  Tags: %s\n", strings.Join(p.Tags, ", "))
			count++
		}
	} else {
		fmt.Printf("👉 No se encontraron publicaciones recientes para el tag: %s\n", tagPrincipal)
	}
}

// manejarMisEstadisticas implementa la Opción 6 del menú de usuario.
func manejarMisEstadisticas(usuario *usuarios.Usuario, gu *usuarios.GestorDeUsuarios, gc *comunidades.GestorComunidades) {
	fmt.Println("\n===============================================================================")
	fmt.Println("VER MIS ESTADÍSTICAS")
	fmt.Println("===============================================================================")

	// Recolección de Datos

	// Datos de Relaciones
	seguidos := relaciones.CantidadSeguidos(usuario)
	seguidores := relaciones.CantidadSeguidores(usuario)
	amigos := len(relaciones.ObtenerAmigosMutuos(usuario))

	ratioSeguidorSeguido := 0.0
	if seguidos > 0 {
		ratioSeguidorSeguido = float64(seguidores) / float64(seguidos)
	}

	// Datos de Publicaciones
	publicacionesUsuario := make([]*publicaciones.Publicacion, 0)
	for _, p := range publicaciones.ListarPublicaciones() {
		if p.Autor == usuario.ObtenerNombre() {
			publicacionesUsuario = append(publicacionesUsuario, p)
		}
	}
	totalPublicaciones := len(publicacionesUsuario)
	tagsMasUsados := obtenerTagsMasUsados(publicacionesUsuario)

	// Datos de Comunidades
	comunidadesMiembro := 0
	comunidadesCreadas := 0
	for _, c := range gc.ObtenerTodasComunidades() {
		if c.EsMiembro(usuario) {
			comunidadesMiembro++
		}
		// Ahora usamos tu función ObtenerAdminsDeComunidad
		admins, err := c.ObtenerAdminsDeComunidad(gu) // Pasamos el gestor de usuarios
		if err == nil {
			for _, admin := range admins {
				if admin.ObtenerID() == usuario.ObtenerID() {
					comunidadesCreadas++
					break // Una vez que encontramos que es admin, no necesitamos revisar los demás admins de esta comunidad.
				}
			}
		}
	}

	// Mostrar Estadísticas
	fmt.Println("\n=== MIS ESTADÍSTICAS DETALLADAS ===")

	// Sección Perfil
	fmt.Println("\n👤 PERFIL:")
	fmt.Printf("   Nombre: %s\n", usuario.ObtenerNombre())
	fmt.Printf("   Miembro desde: %s\n", usuario.ObtenerFechaAlta())

	// Sección Actividad Social
	fmt.Println("\n📊 ACTIVIDAD SOCIAL:")
	fmt.Printf("   Siguiendo: %d usuarios\n", seguidos)
	fmt.Printf("   Seguidores: %d usuarios\n", seguidores)
	fmt.Printf("   Seguimiento mutuo: %d usuarios\n", amigos)
	fmt.Printf("   Ratio seguidor/seguido: %.2f\n", ratioSeguidorSeguido)

	// Sección Comunidades
	fmt.Println("\n🏘️ COMUNIDADES:")
	fmt.Printf("   Miembro de: %d comunidades\n", comunidadesMiembro)
	fmt.Printf("   Comunidades creadas: %d\n", comunidadesCreadas)

	// Sección Publicaciones
	fmt.Println("\n📝 PUBLICACIONES:")
	fmt.Printf("   Total de publicaciones: %d\n", totalPublicaciones)
	fmt.Printf("   Tags únicos utilizados: %d\n", len(tagsMasUsados))

	// Sección Tags más utilizados por el usuario
	fmt.Println("\n📈 ENGAGEMENT:")

	fmt.Println("\n   Tags más utilizados por ti:")
	if len(tagsMasUsados) == 0 {
		fmt.Println("   - No has usado tags en tus publicaciones.")
	} else {
		for i, tr := range tagsMasUsados {
			fmt.Printf("   %d. %s (%d publicaciones)\n", i+1, tr.Tag, tr.Count)
		}
	}
}

// Funcion auxiliar para contar y ordenar los tags más usados por un usuario.
func obtenerTagsMasUsados(publicacionesUsuario []*publicaciones.Publicacion) []publicaciones.TagRank {
	conteo := make(map[string]int)

	for _, p := range publicacionesUsuario {
		for _, tag := range p.Tags {
			conteo[tag]++
		}
	}

	var ranking []publicaciones.TagRank
	for tag, count := range conteo {
		ranking = append(ranking, publicaciones.TagRank{Tag: tag, Count: count})
	}

	// Ordenar de forma descendente por Count
	sort.Slice(ranking, func(i, j int) bool {
		return ranking[i].Count > ranking[j].Count
	})

	// Devolvemos el top 5
	if len(ranking) > 5 {
		return ranking[:5]
	}
	return ranking
}
