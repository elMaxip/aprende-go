package main

import (
	"fmt"
	"time"
)

func decir(texto string) {
	for i := 0; i < 3; i++ {
		fmt.Println(texto)
		time.Sleep(500 * time.Millisecond)
	}
}

func main() {
	// Ejecuta esta función en segundo plano (goroutine)
	go decir("Hola")

	// Se ejecuta en la función principal
	decir("Mundo")
}