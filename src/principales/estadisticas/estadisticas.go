package estadisticas

import (
	"math"
	"trabajo-practico-grupal-las-cuatro-cafeteras/src/principales/comunidades"
	"trabajo-practico-grupal-las-cuatro-cafeteras/src/principales/publicaciones"
	"trabajo-practico-grupal-las-cuatro-cafeteras/src/principales/relaciones"
	"trabajo-practico-grupal-las-cuatro-cafeteras/src/principales/usuarios"
)

// EstadisticasGenerales contiene todas las métricas del sistema.
type EstadisticasGenerales struct {
	// Usuarios
	TotalUsuarios     int
	UsuariosActivos   int
	UsuariosInactivos int

	// Relaciones
	TotalRelaciones       int
	PromedioSeguidos      float64
	MaxSeguidoresNombre   string
	MaxSeguidoresCantidad int

	// Comunidades
	TotalComunidades            int
	PromedioMiembros            float64
	ComunidadMasGrandeNombre    string
	ComunidadMasGrandeMiembros  int
	GrupoMasActivoID            int
	GrupoMasActivoPublicaciones int
	HistogramaTamanios          map[int]int

	// Publicaciones
	TotalPublicaciones            int
	PromedioPublicaciones         float64
	UsuarioMasActivoNombre        string
	UsuarioMasActivoPublicaciones int

	// Tags
	TagsPopulares []publicaciones.TagRank
}

// CalcularEstadisticas calcula y retorna todas las métricas del sistema.
func CalcularEstadisticas(gu *usuarios.GestorDeUsuarios, gc *comunidades.GestorComunidades) *EstadisticasGenerales {

	stats := &EstadisticasGenerales{}

	// Estadísticas de Usuarios
	stats.TotalUsuarios = gu.TotalUsuarios()
	stats.UsuariosActivos = len(gu.UsuariosActivos())
	stats.UsuariosInactivos = stats.TotalUsuarios - stats.UsuariosActivos
	totalUsuariosFloat := float64(stats.TotalUsuarios)

	// Estadísticas de Relaciones
	stats.TotalRelaciones = relaciones.ObtenerTotalRelaciones()

	if totalUsuariosFloat > 0 {
		stats.PromedioSeguidos = float64(stats.TotalRelaciones) / totalUsuariosFloat
		stats.PromedioSeguidos = math.Round(stats.PromedioSeguidos*100) / 100
	}

	// Calcula el usuario con más seguidores
	seguidoresPorID := relaciones.ObtenerConteoSeguidoresPorID(gu)
	seguidoresPorNombre := make(map[string]int)

	for id, count := range seguidoresPorID {
		if user, err := gu.ObtenerUsuarioPorID(id); err == nil {
			seguidoresPorNombre[user.ObtenerNombre()] = count
		}
	}
	stats.MaxSeguidoresNombre, stats.MaxSeguidoresCantidad = UsuarioConMasSeguidores(seguidoresPorNombre)

	// Estadísticas de Comunidades
	comunidadesMap := gc.ObtenerTodasComunidades()
	stats.TotalComunidades = len(comunidadesMap)

	totalMiembros := 0
	stats.ComunidadMasGrandeMiembros = -1
	comunidadesSlice := make([]*comunidades.Comunidad, 0, stats.TotalComunidades)

	for _, c := range comunidadesMap {
		miembros := c.ObtenerCantidadMiembros()
		totalMiembros += miembros

		if miembros > stats.ComunidadMasGrandeMiembros {
			stats.ComunidadMasGrandeMiembros = miembros
			stats.ComunidadMasGrandeNombre = c.ObtenerNombreDeComunidad()
		}
		comunidadesSlice = append(comunidadesSlice, c)
	}

	if stats.TotalComunidades > 0 {
		stats.PromedioMiembros = float64(totalMiembros) / float64(stats.TotalComunidades)
		stats.PromedioMiembros = math.Round(stats.PromedioMiembros*100) / 100
	}

	stats.GrupoMasActivoID, stats.GrupoMasActivoPublicaciones = GrupoMasActivo(comunidadesSlice)

	stats.HistogramaTamanios = HistogramaTamanios(comunidadesSlice)

	publicacionesPorAutor := PublicacionesPorUsuario()
	stats.TotalPublicaciones = len(publicaciones.ListarPublicaciones())

	if totalUsuariosFloat > 0 {
		stats.PromedioPublicaciones = float64(stats.TotalPublicaciones) / totalUsuariosFloat
		stats.PromedioPublicaciones = math.Round(stats.PromedioPublicaciones*100) / 100
	}

	stats.UsuarioMasActivoPublicaciones = -1
	for autor, count := range publicacionesPorAutor {
		if count > stats.UsuarioMasActivoPublicaciones {
			stats.UsuarioMasActivoPublicaciones = count
			stats.UsuarioMasActivoNombre = autor
		}
	}

	stats.TagsPopulares = publicaciones.TagsMasPopulares(5)

	return stats
}

// Cantidad de publicaciones por usuario
func PublicacionesPorUsuario() map[string]int {
	stats := make(map[string]int)
	for _, p := range publicaciones.ListarPublicaciones() {
		stats[p.Autor]++
	}
	return stats
}

// Usuario con más seguidores (requiere pasar map[string]int de seguidores)
func UsuarioConMasSeguidores(seguidores map[string]int) (string, int) {
	top := ""
	max := -1
	for user, cant := range seguidores {
		if cant > max {
			top = user
			max = cant
		}
	}
	return top, max
}

func GrupoMasActivo(listaComunidades []*comunidades.Comunidad) (int, int) {
	topID := 0
	max := -1
	for _, c := range listaComunidades {
		count := len(c.ObtenerFeedDeLaComunidad())
		if count > max {
			max = count
			topID = c.ObtenerIdDeComunidad()
		}
	}
	return topID, max
}

// Histograma de tamaños de grupos
func HistogramaTamanios(listaComunidades []*comunidades.Comunidad) map[int]int {
	hist := make(map[int]int)
	for _, c := range listaComunidades {
		size := len(c.ObtenerFeedDeLaComunidad())
		hist[size]++
	}
	return hist
}
