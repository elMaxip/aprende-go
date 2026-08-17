package main

import (
	"fmt"
	"time"
)

/*
	Acá se crea un canál con buffer (buffered channel). Este no se bloqueará porque tiene espacio para almacenar valores.
	Aunque, para todos los casos, si el canál no tiene ningún valor, el receptor se bloqueará hasta que el canal tenga un
	valor o esté cerrado. El código que utilice el valor del canál se ejecutará cada vez que reciba un valor nuevo.
*/

func emisorVeloz(ch chan int) {
	for i := 1; i <= 3; i++ {
		fmt.Printf("[Emisor] Dejando en el buffer: %d\n", i)
		ch <- i // NO se bloquea porque hay espacio en el buffer (capacidad 3)
	}
	fmt.Println("[Emisor] ¡Ya dejé todo en el buzón y terminé mi trabajo!")
	close(ch) // Cierra el canál, pero los valores siguen existiendo. Es importante para que sepa que no tendrá más valores.
}

func main() {
	// Canal con buffer de capacidad 3
	ch := make(chan int, 3)

	go emisorVeloz(ch)

	// El main se duerme un momento antes de empezar a leer. Esto es para demostrar que el emisor no se bloquea.
	time.Sleep(2 * time.Second)

	fmt.Println("\n[Main] Empezando a retirar del buzón lentamente...")
	for dato := range ch {
		time.Sleep(1 * time.Second) // Simula un procesamiento lento en el main
		fmt.Printf("[Main] Procesado: %d\n", dato)
	}
	fmt.Println("[Main] Fin del programa.")
}
