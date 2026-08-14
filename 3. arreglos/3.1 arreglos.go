package main

import "fmt"

/*
	En Go, un arreglo (array) es una colección de tamaño fijo de elementos del mismo tipo. Su
	longitud forma parte de su tipo, lo que significa que un arreglo de 3 enteros [3]int y uno
	de 5 enteros [5]int son de tipos diferentes.

	En otros lenguajes se comparte su referencia, pero en Go al pasar el arreglo a otra variable
	o función, se copia todo su contenido, no su referencia.
*/

// Declaración
var x [5]int

// Con valores iniciales
var y = [5]int{1, 2, 3, 4, 5}

func main() {
	// Tamaño inferido
	z := [...]int{1, 2, 3}

	// Acesso
	fmt.Println(z[0]) // 1

	for i, v := range z {
		// i es el indice. v es el valor
		fmt.Println(i, v)
	}
}

