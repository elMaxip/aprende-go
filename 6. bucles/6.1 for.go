package main

import "fmt"

/* En Go solo existe el "for" para repetir código */

func main() {
	// Bucle tradicional
	for i := 0; i < 3; i++ {
		fmt.Println(i)
	}

	// Bucle while camuflado
	contador := 0
	for contador < 3 {
		fmt.Println(contador)
		contador++
	}

	// Bucle infinito
	for {
		fmt.Println("Bucle infinito")
		break; // Lo detiene
	}
}