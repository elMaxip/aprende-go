package main

import (
	"fmt"
	"time"
)

/*
	Un select en Go es como un switch pero enfocado en la concurrencia y los canales. Permite que una goroutina espere
	y gestione operaciones de lectura o escritura en múltiples canales de manera simultánea.
*/

func main() {
	ch1 := make(chan int)
	ch2 := make(chan int)

	go func() {
		time.Sleep(2 * time.Second)
		ch1 <- 10
	}()

	go func() {
		time.Sleep(3 * time.Second)
		ch2 <- 20
	}()

	// El primer canál que envíe un dato ejecutará su código y no esperará a que el otro canál reciba su dato, simplemente termina el programa.
	select {
	case valor := <-ch1:
		fmt.Println("Resultado de canal 1: ", valor) // Se ejecutará este porque tarda 2 segundos
	case valor := <-ch2:
		fmt.Println("Resultado de canal 2: ", valor) // Nunca se ejecutará
	}
}