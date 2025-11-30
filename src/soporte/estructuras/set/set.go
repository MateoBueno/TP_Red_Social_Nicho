package set

import (
	"fmt"
	"strings"
)

// Set implementa un conjunto sobre un map.
type Set[T comparable] struct {
	elements map[T]bool
}

// NewSet crea un nuevo conjunto vacío y lo inicializa con los elementos especificados.
//
// Uso:
//
//	s1 := set.NewSet[int]() // Crea un nuevo conjunto vacío.
//	s2 := set.NewSet[int](1, 2, 3) // Crea un nuevo conjunto con los elementos 1, 2 y 3.
//
// Parámetros:
//   - `elements`: los elementos con los que inicializar el conjunto.
func NewSet[T comparable](elements ...T) *Set[T] {
	s := &Set[T]{elements: make(map[T]bool)}
	for _, v := range elements {
		s.Add(v)
	}
	return s
}

// Contains verifica si el conjunto contiene el elemento especificado.
//
// Uso:
//
//	if s.Contains(10) {
//		fmt.Println("El conjunto contiene el elemento 10.")
//	}
//
// Parámetros:
//   - `element`: el elemento a buscar en el conjunto.
//
// Retorna:
//   - `true` si el conjunto contiene el elemento; `false` en caso contrario.
func (s *Set[T]) Contains(element T) bool {
	return s.elements[element]
}

// Add agrega los elementos especificados al conjunto.
//
// Uso:
//
//	s.Add(10, 20, 30) // Agrega los elementos 10, 20 y 30 al conjunto.
//
// Parámetros:
//   - `elements`: los elementos a agregar al conjunto.
func (s *Set[T]) Add(elements ...T) {
	for _, v := range elements {
		s.elements[v] = true
	}
}

// Remove elimina el elemento especificado del conjunto.
//
// Uso:
//
//	s.Remove(10) // Elimina el elemento 10 del conjunto.
//
// Parámetros:
//   - `element`: el elemento a eliminar del conjunto.
func (s *Set[T]) Remove(element T) {
	delete(s.elements, element)
}

// Size devuelve la cantidad de elementos en el conjunto.
//
// Uso:
//
//	size := s.Size() // Obtiene la cantidad de elementos en el conjunto.
//
// Retorna:
//   - la cantidad de elementos en el conjunto.
func (s *Set[T]) Size() int {
	return len(s.elements)
}

// Values devuelve los elementos del conjunto.
//
// Uso:
//
//	values := s.Values() // Obtiene los elementos del conjunto como un slice.
//
// Retorna:
//   - los elementos del conjunto como un slice.
func (s *Set[T]) Values() []T {
	slice := make([]T, 0, s.Size())
	for i := range s.elements {
		slice = append(slice, i)
	}
	return slice
}

// String devuelve una representación en cadena del conjunto.
//
// Uso:
//
//	fmt.Println(s) // Muestra el conjunto como una cadena.
//
// Retorna:
//   - una representación en cadena del conjunto.
func (s *Set[T]) String() string {
	str := "Set: {"
	strValues := make([]string, 0, len(s.elements))
	for v := range s.elements {
		strValues = append(strValues, fmt.Sprint(v))
	}
	str += strings.Join(strValues, ", ")
	str += "}"
	return str
}

// Intersection crea un nuevo conjunto con los elementos comunes.
func (s *Set[T]) Intersection(other *Set[T]) *Set[T] {
	result := NewSet[T]()
	for v := range s.elements {
		if other.elements[v] {
			result.Add(v)
		}
	}
	return result
}

// UnionWith agrega todos los elementos de 'other' al conjunto actual.
func (s *Set[T]) UnionWith(other *Set[T]) {
	if s == nil || other == nil {
		return
	}
	for v := range other.elements {
		s.elements[v] = true
	}
}
