package main

import "fmt"

/* El "for range" se usa para iterar colecciones de datos. Devuelve el indice y valor */

func main() {
	// Iterar arreglo
	nombres := []string{"John", "Maxi"}
	for indice, valor := range nombres {
		fmt.Printf("Índice: %d, Nombre: %s\n", indice, valor)
	}

	// Iterar map

	capitales := map[string]string{"Chile": "Santiago", "Francia": "París"}

	// Nota: el orden es aleatorio cada vez que se ejecuta
	for pais, capital := range capitales {
		fmt.Printf("La capital de %s es %s\n", pais, capital)
	}

	// Iterar cadenas de texto: Go no itera letra por letra de forma simple, sino 
	// que itera Runas (Runes), que son los puntos de código Unicode de cada carácter.
	texto := "Golang"

	for idx, letra := range texto {
		fmt.Printf("Byte pos: %d, Carácter: %s\n", idx, string(letra))
	}

}