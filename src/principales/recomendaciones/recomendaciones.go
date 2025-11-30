package recomendaciones

import (
	"slices"
	"sort"
	"strings"
	"trabajo-practico-grupal-las-cuatro-cafeteras/src/principales/comunidades"
	"trabajo-practico-grupal-las-cuatro-cafeteras/src/principales/relaciones"
	"trabajo-practico-grupal-las-cuatro-cafeteras/src/principales/usuarios"
)

// RecomendacionUsuario representa una recomendación de usuario
type RecomendacionUsuario struct {
	usuario    *usuarios.Usuario
	puntuacion float64
	razon      string
}

// RecomendacionGrupo representa una recomendación de grupo
type RecomendacionGrupo struct {
	grupo      *comunidades.Comunidad
	puntuacion float64
	razon      string
}

// Funciones principales
// Funciones principales de recomendaciones
func RecomendarUsuarios(usuario *usuarios.Usuario, gestorUsuarios *usuarios.GestorDeUsuarios, limite int) []RecomendacionUsuario {
	recomendaciones := make([]RecomendacionUsuario, 0)

	// Estrategia 1: Amigos de amigos
	recomendaciones = append(recomendaciones, obtenerAmigosDeAmigos(usuario, gestorUsuarios)...)

	// Estrategia 2: Usuarios con intereses similares
	recomendaciones = append(recomendaciones, obtenerUsuariosSimilares(usuario, gestorUsuarios)...)

	// Eliminar duplicados y ordenar por puntuación
	recomendaciones = eliminarDuplicadosYOrdenarUsuarios(recomendaciones)

	// Limitar resultados
	if len(recomendaciones) > limite {
		recomendaciones = recomendaciones[:limite]
	}

	return recomendaciones
}

func RecomendarGrupos(usuario *usuarios.Usuario, gestorComunidades *comunidades.GestorComunidades, limite int) []RecomendacionGrupo {
	recomendaciones := make([]RecomendacionGrupo, 0)

	// Grupos por intereses similares
	recomendaciones = append(recomendaciones, obtenerGruposPorIntereses(usuario, gestorComunidades)...)

	// Eliminar duplicados y ordenar
	recomendaciones = eliminarDuplicadosYOrdenarGrupos(recomendaciones)

	// Limitar resultados
	if len(recomendaciones) > limite {
		recomendaciones = recomendaciones[:limite]
	}

	return recomendaciones
}

// Función adicional para usuarios similares (que falta en tu código)
func obtenerUsuariosSimilares(usuario *usuarios.Usuario, gestorUsuarios *usuarios.GestorDeUsuarios) []RecomendacionUsuario {
	recomendaciones := make([]RecomendacionUsuario, 0)

	todosUsuarios := obtenerTodosLosUsuarios(gestorUsuarios)
	interesesUsuario := usuario.ObtenerIntereses()

	for id, otroUsuario := range todosUsuarios {
		// Saltar si es el mismo usuario o ya son amigos
		if id == usuario.ObtenerID() || esAmigo(usuario, otroUsuario) {
			continue
		}

		// Calcular similitud de intereses
		interesesOtro := otroUsuario.ObtenerIntereses()
		similitud := calcularSimilitudIntereses(interesesUsuario, interesesOtro)
		if similitud > 0.3 {
			interesesComunes := obtenerInteresesComunes(interesesUsuario, interesesOtro)
			razon := "Intereses similares"
			if len(interesesComunes) > 0 {
				razon = "Intereses similares: " + strings.Join(interesesComunes, ", ")
			}

			recomendaciones = append(recomendaciones, RecomendacionUsuario{
				usuario:    otroUsuario,
				puntuacion: similitud,
				razon:      razon,
			})
		}
	}

	return recomendaciones
}

// Algoritmos de recomendación
func obtenerTodosLosUsuarios(g *usuarios.GestorDeUsuarios) map[int]*usuarios.Usuario {
	return g.UsuariosActivos()
}
func obtenerAmigosDeAmigos(usuario *usuarios.Usuario, g *usuarios.GestorDeUsuarios) []RecomendacionUsuario {
	recomendaciones := []RecomendacionUsuario{}

	// Obtener amigos de primer grado
	amigos := relaciones.ObtenerAmigosMutuos(usuario)

	for _, amigoID := range amigos {
		// Verificar y obtener el objeto del amigo de 1er grado
		amigoL, err := g.ObtenerUsuarioPorID(amigoID)
		if err != nil || amigoL == nil {
			continue // Saltamos este amigo si no existe
		}

		// Obtener amigos del amigo (amigos de segundo grado)
		amigosDelAmigo := relaciones.ObtenerAmigosMutuos(amigoL)

		for _, amigoDeAmigoID := range amigosDelAmigo {
			// Verificar y obtener el objeto del amigo de 2do grado
			amigoDeAmigoL, err := g.ObtenerUsuarioPorID(amigoDeAmigoID)
			if err != nil || amigoDeAmigoL == nil {
				continue // Saltamos este amigo de amigo si no existe
			}

			//  Evitar recomendarse a sí mismo
			if amigoDeAmigoID == usuario.ObtenerID() {
				continue
			}
			if esAmigo(usuario, amigoDeAmigoL) {
				continue
			}

			puntuacion := 1.0 // Puntaje inicial por ser amigo de un amigo
			razon := "Es amigo de tu amigo " + amigoL.ObtenerNombre()

			recomendaciones = append(recomendaciones, RecomendacionUsuario{
				usuario:    amigoDeAmigoL,
				puntuacion: puntuacion,
				razon:      razon,
			})
		}
	}
	return recomendaciones
}

func obtenerGruposPorIntereses(usuario *usuarios.Usuario, comunidad *comunidades.GestorComunidades) []RecomendacionGrupo {
	recomendaciones := make([]RecomendacionGrupo, 0)

	interesesUsuario := usuario.ObtenerIntereses()
	todosGrupos := comunidad.ObtenerTodasComunidades()
	gruposUsuario := comunidad.ObtenerComunidadesDeUsuario(usuario)

	// Crear mapa de grupos del usuario
	gruposUsuarioMap := make(map[int64]bool)
	for _, grupo := range gruposUsuario {
		gruposUsuarioMap[int64(grupo.ObtenerIdDeComunidad())] = true
	}

	for _, grupo := range todosGrupos {
		// Saltar si el usuario ya está en el grupo
		if gruposUsuarioMap[int64(grupo.ObtenerIdDeComunidad())] {
			continue
		}

		// Calcular coincidencia de intereses con el interes del grupo
		interesGrupo := grupo.ObtenerIntereses()
		similitud := calcularSimilitudIntereses(interesesUsuario, interesGrupo)
		if similitud >= 0.5 {
			recomendaciones = append(recomendaciones, RecomendacionGrupo{
				grupo:      grupo,
				puntuacion: similitud,
				razon:      "interes '" + strings.Join(grupo.ObtenerIntereses(), ", ") + "' coincide con tus intereses",
			})
		}
	}

	return recomendaciones
}

// Funciones auxiliares
func calcularSimilitudIntereses(intereses1, intereses2 []string) float64 {
	if len(intereses1) == 0 || len(intereses2) == 0 {
		return 0.0
	}

	// Convertir a map para búsqueda rápida
	mapIntereses1 := make(map[string]bool)
	for _, interes := range intereses1 {
		mapIntereses1[strings.ToLower(interes)] = true
	}

	coincidencias := 0
	for _, interes := range intereses2 {
		if mapIntereses1[strings.ToLower(interes)] {
			coincidencias++
		}
	}
	totalUnicos := len(intereses1) + len(intereses2) - coincidencias
	if totalUnicos == 0 {
		return 0.0
	}

	return float64(coincidencias) / float64(totalUnicos)
}

func obtenerInteresesComunes(intereses1, intereses2 []string) []string {
	if len(intereses1) == 0 || len(intereses2) == 0 {
		return []string{}
	}
	var interesesComunes []string
	for _, intrs1 := range intereses1 {
		for _, intrs2 := range intereses2 {
			if intrs1 == intrs2 {
				interesesComunes = append(interesesComunes, intrs1)
				break
			}
		}
	}
	return interesesComunes
}

func esAmigo(usuario1, usuario2 *usuarios.Usuario) bool {
	return slices.Contains(relaciones.ObtenerSeguidos(usuario1), usuario2.ObtenerID())
}

func eliminarDuplicadosYOrdenarUsuarios(recomendaciones []RecomendacionUsuario) []RecomendacionUsuario {
	unicos := make(map[int64]RecomendacionUsuario)

	for _, rec := range recomendaciones {
		if existente, ok := unicos[int64(rec.usuario.ObtenerID())]; ok {
			// Si ya existe, mantener la de mayor puntuación
			if rec.puntuacion > existente.puntuacion {
				unicos[int64(rec.usuario.ObtenerID())] = rec
			}
		} else {
			unicos[int64(rec.usuario.ObtenerID())] = rec
		}
	}

	result := make([]RecomendacionUsuario, 0, len(unicos))
	for _, rec := range unicos {
		result = append(result, rec)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].puntuacion > result[j].puntuacion
	})

	return result
}

// eliminarDuplicadosYOrdenarGrupos similar para grupos
func eliminarDuplicadosYOrdenarGrupos(recomendaciones []RecomendacionGrupo) []RecomendacionGrupo {
	unicos := make(map[int64]RecomendacionGrupo)

	for _, rec := range recomendaciones {
		if existente, ok := unicos[int64(rec.grupo.ObtenerIdDeComunidad())]; ok {
			if rec.puntuacion > existente.puntuacion {
				unicos[int64(rec.grupo.ObtenerIdDeComunidad())] = rec
			}
		} else {
			unicos[int64(rec.grupo.ObtenerIdDeComunidad())] = rec
		}
	}

	result := make([]RecomendacionGrupo, 0, len(unicos))
	for _, rec := range unicos {
		result = append(result, rec)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].puntuacion > result[j].puntuacion
	})

	return result
}

func (ru *RecomendacionUsuario) ObtenerUsuario() *usuarios.Usuario {
	return ru.usuario
}

func (ru *RecomendacionUsuario) ObtenerPuntuacion() float64 {
	return ru.puntuacion
}

func (ru *RecomendacionUsuario) ObtenerRazon() string {
	return ru.razon
}

func (rg *RecomendacionGrupo) ObtenerComunidad() *comunidades.Comunidad {
	return rg.grupo
}

func (rg *RecomendacionGrupo) ObtenerPuntuacionDeComunidad() float64 {
	return rg.puntuacion
}

func (rg *RecomendacionGrupo) ObtenerRazonDeComunidad() string {
	return rg.razon
}
