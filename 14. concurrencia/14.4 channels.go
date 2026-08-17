package main

import (
	"fmt"
	"time"
)

/*
	Una goroutine puede producir un dato. Un channel es un mecanismo para que goroutines se comuniquen
	y/o sincronicen.
*/

func contar(ch chan int) {
	total := 0
	fmt.Println("Contando...")
	for i := 0; i < 4; i++ {
		total++
		time.Sleep(500 * time.Millisecond)
	}

	ch <- total // Enviamos el dato al canal
}

func main() {
	ch := make(chan int) // Creamos un canal que transporta int
	go contar(ch)

	/* 
		Con esto recibimos el dato. Acá se detendrá el hilo hasta tener un dato.
	*/
	contador := <-ch
	fmt.Println(contador)
}