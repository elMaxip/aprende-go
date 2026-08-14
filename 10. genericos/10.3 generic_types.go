package main

import "fmt"

/*
	No solo las funciones pueden ser genéricas, también puedes crear
	estructuras (structs) e interfaces que contengan tipos dinámicos.
*/

// Caja es una estructura genérica que guarda cualquier tipo T
type Caja[T any] struct {
	Contenido T
}

// Una interfaz genérica
type Contenedor[T any] interface {
	Obtener() T
}

func (c *Caja) ObtenerValor() {

}

func main() {
	// Creamos una caja específicamente para guardar un string
	cajaTexto := Caja[string]{Contenido: "Un secreto"}

	// Creamos una caja específicamente para guardar un entero
	cajaNumero := Caja[int]{Contenido: 100}

	fmt.Println(cajaTexto.Contenido)
	fmt.Println(cajaNumero.Contenido)
}
