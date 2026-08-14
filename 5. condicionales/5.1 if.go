package main

import "fmt"

func main() {
	// Condicional normal
	edad := 20

	if edad >= 18 {
		fmt.Println("Eres mayor de edad.")
	} else if edad == 17 {
		fmt.Println("Casi eres mayor de edad.")
	} else {
		fmt.Println("Eres menor de edad.")
	}

	/* 
		Esta es una de las características más queridas de Go. Te 
		permite declarar una variable y evaluarla en la misma línea del if.
		
		La variable declarada solo existe dentro del bloque del if y sus else 
		(ayuda a limpiar la memoria del programa).

		Se separa de la condición mediante un punto y coma (;)
	*/

	edades := map[string]int{}

	if valor, ok := edades["Alicia"]; ok {
		fmt.Println("Alicia existe y su edad es:", valor)
	} else {
		fmt.Println("Alicia no existe en el mapa.")
	}

	// Aquí 'valor' y 'ok' ya no existen; se borraron de la memoria.
}