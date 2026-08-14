package main

import "fmt"

/*
	¿Qué pasa si en tu función genérica necesitas usar el operador + o >? No
	puedes usar any, porque any acepta tipos como structs o bools que no se
	pueden sumar. Las Type Constraints te permiten limitar qué tipos puede
	aceptar tu genérico.

	Go ofrece el paquete cmp (o puedes definir tu propia interfaz de tipos
	usando el operador |)
*/

// Creamos una restricción: 'T' solo puede ser int O float64
type Numerico interface {
	int | float64
}

// Ahora Go nos deja usar el operador '+' de forma segura
func Sumar[T Numerico](a T, b T) T {
	return a + b
}

func main() {
	fmt.Println(Sumar[int](5, 10))        // Válido
	fmt.Println(Sumar[float64](1.5, 2.5)) // Válido

	// Sumar[string]("a", "b") -> ERROR de compilación: string no cumple Numerico
}
