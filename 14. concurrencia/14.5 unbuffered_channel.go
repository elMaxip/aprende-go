package main

import (
	"fmt"
	"time"
)

/*
	Antes creamos un canal sin capacidad, el cual se llama canal sin buffer (unbuffered channel).
	Se puede bloquear tanto el emisor como receptor. El emisor se bloquea esperando a un receptor,
	esto sucede porque el canal no tiene buffer, o sea, capacidad para almacenar valores, por ende
	quiere pasar el valor rapidamente al receptor. Si el canál no tiene valor y el receptor lo quiere,
	este esperará, o sea, bloqueará el hilo del receptor hasta tener mínimo un valor del canál. La parte
	del código del receptor en donde utiliza el valor del canál, se ejecutará cada vez que reciba un valor
	nuevo.
*/

func emisorLento(ch chan int) {
	for i := 1; i <= 3; i++ {
		time.Sleep(1 * time.Second) // Simula procesar o calcular algo lento
		fmt.Printf("[Emisor] Intentando enviar: %d\n", i)
		ch <- i // Se bloquea aquí hasta que el main lo reciba
		fmt.Printf("[Emisor] ¡Dato %d entregado con éxito!\n", i)
	}
	close(ch) // Cierra el canál, pero los valores siguen existiendo. Es importante para que sepa que no tendrá más valores.
}

func main() {
	// Canal sin buffer
	ch := make(chan int)

	go emisorLento(ch)

	/* 
		Si el canál solo tendrá un valor, podemos usar

			dato := <-ch

		el programa esperará a que tenga un valor.
	*/

	fmt.Println("[Main] Esperando datos...")
	/* 
		Podemos recorrer un channel, pero es diferente que cuando usamos un slice o un arreglo. En un channel
		tomará el primer valor y luego lo elimina del channel, toma el siguiente y repite hasta quedarse sin 
		valores. Por esa misma razón hay que cerrar el canál o si no seguirá esperando que valores lleguen 
		para ejecutar el código dentro del bucle.
	*/
	for dato := range ch {
		fmt.Printf("[Main] Procesado: %d\n\n", dato)
	}
	fmt.Println("[Main] Fin del programa.")
}