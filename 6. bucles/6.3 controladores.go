package main

import "fmt"

/* Sirve para alterar el flujo del bucle */

func main() {
	for i := 1; i <= 5; i++ {
		if i == 2 {
			continue // Se salta el 2, no lo imprime
		}
		if i == 4 {
			break // Detiene el bucle por completo al llegar al 4
		}
		fmt.Println(i) // Solo imprimirá: 1 y 3
	}
}