package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"trabajo-practico-grupal-las-cuatro-cafeteras/src/principales/comunidades"
	"trabajo-practico-grupal-las-cuatro-cafeteras/src/principales/usuarios"
	"trabajo-practico-grupal-las-cuatro-cafeteras/src/soporte/interfaz"
)

func leerEntrada() string {
	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	return strings.TrimSpace(input)
}

func main() {
	gestorUsuarios := usuarios.NewGestorDeUsuarios()
	gestorComunidades := comunidades.NewGestorComunidades()

	fmt.Println("=====================================")
	fmt.Println("🌐 Red Social - Las cuatro cafeteras")
	fmt.Println("=====================================")
	fmt.Println()

	for {
		fmt.Println("Seleccione una opción:")
		fmt.Println("1. Ejecutar interfaz CLI interactiva")
		fmt.Println("2. Salir")
		fmt.Print("Opción: ")

		opcionStr := leerEntrada()
		opcion, err := strconv.Atoi(opcionStr)

		if err != nil {
			fmt.Println("\n❌ Error: Opción no válida. Ingresa un número.")
			continue
		}

		switch opcion {
		case 1:
			interfaz.EjecutarCLIInteractiva(gestorUsuarios, gestorComunidades)
		case 2:
			fmt.Println("\n===============================================================================")
			fmt.Println("SALIR DEL SISTEMA")
			fmt.Println("===============================================================================")
			fmt.Println("\n¡Gracias por usar Red Social de Nicho!")
			fmt.Println("Desarrollado como Trabajo Práctico de Algoritmos y Programación II")
			fmt.Println("Universidad Nacional de Tres de Febrero")
			fmt.Println("👋")
			return
		default:
			fmt.Println("\n❌ Opción no reconocida. Intenta de nuevo.")
		}
	}
}
