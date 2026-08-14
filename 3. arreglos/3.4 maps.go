package main

import "fmt"

/* La típica estructura de clave-valor */

func main() {
	// Creación de un map
	edades := map[string]int{
		"John": 30,
	}

	// Agregar o actualizar
	edades["Maxi"] = 25

	// Eliminar
	delete(edades, "John")

	// Iterar en el mapa
	for clave, valor := range edades {
		fmt.Println(clave, valor)
	}

	// Importante: si la clave no existe, tomará el valor cero de tipo de valor
	fmt.Println(edades["Agus"]) // 0. Pero si fuera string daría comillas ("")

	/* 
		Esto representa un problema porque ¿cómo sabemos si está o no el dato?
		Porque la clave puede existir, pero tiene el valor 0. O no existe y tiene
		da valor cero. Es una ambiguedad peligrosa.

		Para resolver eso, Go devuelve dos valores cuando se lee un mapa: el valor
		y un booleano que dice si encontró o no el valor. Esto se llama Comma-Ok Idiom.
	*/

	valor, ok := edades["Juan"]

	if ok {
		fmt.Println(valor)
	} else {
		fmt.Println("El valor no fué encontrado")
	}
}