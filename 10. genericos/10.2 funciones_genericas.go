package main

import "fmt"

/*
	Una función genérica define parámetros de tipo entre
	corchetes [...] antes de los parámetros normales de la función
*/

// T representa un tipo que decidirá quien llame a la función
// 'any' aquí significa que T puede ser cualquier tipo en este ejemplo
func ImprimirSlice[T any](s []T) {
	for _, v := range s {
		fmt.Print(v, " ")
	}
	fmt.Println()
}

func main() {
	letras := []string{"a", "b", "c"}
	numeros := []int{1, 2, 3}

	// Usamos la misma función para tipos totalmente distintos
	ImprimirSlice(letras)
	ImprimirSlice(numeros)
}
