package main

import (
	"fmt"
	"time"
)

/*
	Un worker pool (grupo de trabajadores) es un patrón de diseño de concurrencia que se usa para gestionar y limitar el número
	de tareas que se ejecutan al mismo tiempo. Imagina 3 empelados y 10 solicitudes. Los 3 empleados toman una solicitud, la procesan
	y dejan en la bandeja de salida. Cuando uno termina, toma la siguiente solicitud.

	Usar workers evitan el consumo excesivo de memoria o CPU. Si disparas un millón de goroutinas de golpe, puedes agotar la memoria del
	sistema. Con un worker pool, limitas el paralelismo exacto que tu servidor puede soportar. Se quedan vivas esperando trabajo. Es fácil
	de escalar.
*/

// Este es el "Worker" (Trabajador). Cada uno se ejecuta en su propia Goroutine.
// Lee tareas del canal 'tareas' y envía los resultados al canal 'resultados'.
func trabajador(id int, tareas <-chan int, resultados chan<- int) {
	// Como un range sobre un canal es infinito hasta que se cierre, el worker esperará a que le des trabajo.
	for tarea := range tareas {
		fmt.Printf("Trabajador %d comenzó la tarea %d\n", id, tarea)
		
		// Simulamos que la tarea toma 1 segundo (ej. procesar una imagen o un archivo)
		time.Sleep(time.Second) 
		
		fmt.Printf("Trabajador %d terminó la tarea %d\n", id, tarea)
		resultados <- tarea * 2 // El resultado es el doble del número de tarea
	}
}

func main() {
	numTareas := 5
	numTrabajadores := 3

	// Creamos canales con búfer para no bloquear la ejecución inicial
	tareas := make(chan int, numTareas)
	resultados := make(chan int, numTareas)

	// 1. Encendemos los trabajadores (Workers)
	for w := 1; w <= numTrabajadores; w++ {
		go trabajador(w, tareas, resultados)
	}

	// 2. Enviamos las 5 tareas a la cola de entrada
	for t := 1; t <= numTareas; t++ {
		tareas <- t
	}
	close(tareas) // Cerramos el canal para avisar a los trabajadores que no habrá más tareas

	// 3. Recolectamos todos los resultados de la bandeja de salida
	for r := 1; r <= numTareas; r++ {
		res := <-resultados
		fmt.Printf("Resultado recibido de la tarea: %d\n", res)
	}
}