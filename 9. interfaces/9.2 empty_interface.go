package main

import "fmt"

/*
	Es una interfaz que no define ningún método
*/

// Dos formas de declarar una
var dato interface{}
var dato2 any

// Es parecido al "any" de TS
func mostrarCualquierCosa(x any) {
	fmt.Println(x)
}

func main() {
	mostrarCualquierCosa(42)     // Acepta un entero
	mostrarCualquierCosa("Hola") // Acepta un string
	mostrarCualquierCosa(true)   // Acepta un booleano

	/*
		El problema con esto es que no hay tipado y no se puede usar el valor directamente. Para usarlo
		hay que hacer algo llamado aserción de tipos (type assertion).
	*/

	var contenedor any = 10

	numeroReal, ok := contenedor.(int) // Le dice a "Go" que adentro sí hay un entero. Sin esta línea, daría error al declarar la variable
	if ok {
		total := numeroReal + 10
		fmt.Println(total)
	}
}
