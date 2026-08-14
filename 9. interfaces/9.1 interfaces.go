package main

import "fmt"

/*
	Las interfaces en Go son tipos que definen conjuntos de métodos, pero
	no contienen código ni variables; solo declaran qué puede hacer un objeto,
	no cómo lo hace. A diferencia de otros lenguajes (como Java o C#), en Go
	la implementación es implícita: no usas una palabra clave como implements.
	Si tu tipo de dato tiene los mismos métodos que pide la interfaz, Go la
	implementa automáticamente.
*/

// Definir la interfaz con un comportamiento
type Hablador interface {
	Hablar() string
}

// Crear una estructura (tipo concreto)
type Perro struct{}

// Le agregamos el método a la estructura de "Perro"
func (p Perro) Hablar() string {
	return "Guau!"
}

// Una función que acepta la interfaz. Aceptará "Perro" porque tiene el método "Hablar"
func HacerHablar(h Hablador) {
	fmt.Println(h.Hablar())
}

func main() {
	miPerro := Perro{}
	HacerHablar(miPerro) // Imprime: Guau!
}
