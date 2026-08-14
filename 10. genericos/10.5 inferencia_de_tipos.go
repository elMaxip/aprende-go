package main

import "fmt"

/*
	Escribir Sumar[int](5, 10) o ImprimirSlice[string](letras) puede volverse
	tedioso. Por suerte, el compilador de Go es inteligente. Si le pasas
	argumentos claros, Go deduce automáticamente el tipo y te permite omitir
	los corchetes.
*/

func Duplicar[T any](valor T) T {
	return valor
}

func main() {
	// Opción larga y explícita:
	resultado1 := Duplicar[int](10)

	// Opción con Inferencia de Tipos (Limpia y recomendada):
	// Go ve que le pasas un string, por ende asume que T es string automáticamente.
	resultado2 := Duplicar("Hola")

	fmt.Println(resultado1, resultado2)
}
