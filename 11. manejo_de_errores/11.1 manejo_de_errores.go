package main

import (
	"errors"
	"fmt"
)

/*
	En Go, los errores se manejan retornando un valor de tipo error como
	último parámetro de las funciones. Si todo sale bien, este valor es nil.

	No se usan try/catch, son valores, las funciones retornan un valor y un error
*/

// La función retorna el resultado y un error
func dividir(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("no se puede dividir por cero")
	}
	return a / b, nil // nil significa "sin error"
}

func main() {
	resultado, err := dividir(10, 0)
	if err != nil {
		// Aquí se captura y maneja el error
		fmt.Println("Error detectado:", err)
		return
	}
	fmt.Println("Resultado:", resultado)
}
