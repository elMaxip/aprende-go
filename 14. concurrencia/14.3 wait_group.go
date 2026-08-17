package main

import (
	"fmt"
	"sync"
	"time"
)

/*
	Hay un problema. El ejemplo anterior funciona porque el programa aún seguía ejecutandose por ejecutar
	la última función "decir("Mundo")", pero si el programa hubiera terminado, la goroutina también lo
	hubiera hecho y por ende no habría tenido la oportunidad de ejecutar "decir("Hola")". ¿Cómo hacemos que
	que una goroutina espera a otra? Ahí aparece "sync.WaitGroup". Sirve para decir que tengo varias tareas
	concurrentes y que espere a que todas terminen.
*/

var wg sync.WaitGroup

func decir(texto string) {
	defer wg.Done() // Disminuye en 1 el contador
	for i := 0; i < 3; i++ {
		fmt.Println(texto)
		time.Sleep(500 * time.Millisecond)
	}
}

func main() {
	wg.Add(2) // Inicia un contador de tareas que se ejecutarán concurrentemente
	go decir("Hola")
	go decir("Mundo")

	wg.Wait() // Espera a que el contador termine
	fmt.Println("Goroutinas terminadas")

	// Si no hubieramos usado el paquete "sync", al ejecutar el ultimo print, el programa hubiera terminado junto a las goroutinas que no iniciaron su trabajo.
}