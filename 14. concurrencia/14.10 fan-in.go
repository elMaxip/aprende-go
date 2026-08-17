package main

import (
	"fmt"
	"sync"
	"time"
)

/*
	Los patrones de concurrencia en Golang son soluciones reutilizables diseñadas para estructurar,
	sincronizar y comunicar tareas independientes de forma segura y eficiente. Ahora veremos el patrón
	fan-in (o multiplexación) que consiste en consolidar múltiples canales de entrada en un único canal
	de salida.

	Funciona así:
	- generadores: creas varias funciones (goroutinas) que realizan un trabajo y devuelven su propio canal
	de salida

	- Multiplexor: creas una función central (fanIn) que lee de todos esos canales individuales

	- Canal único: El multiplexor redirige cada mensaje que recibe hacia un único canal unificado.

	- Consumidor: Tu código principal lee solo de ese canal unificado, sin importarle quién generó el dato.
*/

// Generador: produce mensajes en su propio canal
func productor(nombre string, delay time.Duration) <-chan string {
	ch := make(chan string)
	go func() {
		for i := 1; i <= 3; i++ {
			time.Sleep(delay)
			ch <- fmt.Sprintf("[%s] Mensaje %d", nombre, i)
		}
		close(ch) // Cerramos al terminar
	}()
	return ch
}

// Función Fan-In: une múltiples canales en uno solo
func fanIn(canales ...<-chan string) <-chan string {
	salida := make(chan string)
	
	// Usamos un WaitGroup para saber cuándo cierran todos los canales de entrada
	var wg sync.WaitGroup 

	// Función que copia de un canal de entrada al canal de salida
	multiplexar := func(c <-chan string) {
		defer wg.Done()
		for msg := range c {
			salida <- msg
		}
	}

	wg.Add(len(canales))
	for _, c := range canales {
		go multiplexar(c)
	}

	// Goroutine para cerrar el canal de salida cuando todos terminen
	go func() {
		wg.Wait()
		close(salida)
	}()

	return salida
}

func main() {
	// Iniciamos dos productores independientes
	canalA := productor("Servicio A", 500*time.Millisecond)
	canalB := productor("Servicio B", 300*time.Millisecond)

	// Fusionamos los canales usando Fan-In
	canalUnificado := fanIn(canalA, canalB)

	// Consumimos los datos de forma centralizada
	for mensaje := range canalUnificado {
		fmt.Println(mensaje)
	}
	fmt.Println("¡Todos los datos procesados!")
}