package main

import (
	"fmt"
	"sync"
	"time"
)

/*
	El mutex es una herramienta que evita que dos o más procesos modifiquen los mismos datos al mismo tiempo.
	Si el baño está libre, entras y echas el pestillo. Mientras estés adentro, nadie más puede entrar; si alguien
	lo intenta, tiene que esperar en la cola. Cuando terminas, abres el pestillo y sales. Ahora la siguiente persona
	puede entrar.

	Las goroutines corren al mismo tiempo y comparten memoria. Si dos de ellas intentan cambiar una variable exactamente
	al mismo segundo, los datos se corrompen. Esto se conoce como condición de carrera. El mutex obliga a las tareas a
	hacer fila para que los datos se actualicen en orden y sin errores.
*/

var (
	saldoInseguro = 0
	saldoSeguro   = 0
	mutex         sync.Mutex
)

// FUNCIÓN INSEGURA: No usa Mutex. 
// Múltiples goroutines intentarán leer y escribir al mismo tiempo.
func simularSinMutex(wg *sync.WaitGroup) {
	defer wg.Done()
	
	// Simulamos un pequeño retraso de procesamiento para forzar el choque.
	actual := saldoInseguro
	time.Sleep(time.Nanosecond) 
	saldoInseguro = actual + 1
}

// FUNCIÓN SEGURA: Usa Mutex para que solo pase una goroutine a la vez.
func simularConMutex(wg *sync.WaitGroup) {
	defer wg.Done()

	mutex.Lock()   // Cerramos el candado
	actual := saldoSeguro
	time.Sleep(time.Nanosecond)
	saldoSeguro = actual + 1
	mutex.Unlock() // Abrimos el candado
}

func main() {
	var wg sync.WaitGroup
	totalGoroutines := 1000

	fmt.Println("Iniciando simulación con 1000 goroutines...")

	// 1. Ejecución SIN Mutex
	for i := 0; i < totalGoroutines; i++ {
		wg.Add(1)
		go simularSinMutex(&wg)
	}
	wg.Wait() // Esperamos a que terminen todas

	// 2. Ejecución CON Mutex
	for i := 0; i < totalGoroutines; i++ {
		wg.Add(1)
		go simularConMutex(&wg)
	}
	wg.Wait() // Esperamos a que terminen todas

	// --- RESULTADOS ---
	fmt.Println("\n=== RESULTADOS FINALES ===")
	fmt.Printf("Esperado:          %d\n", totalGoroutines)
	fmt.Printf("SIN Mutex (Caos):  %d (MALOO suele ser menor a %d)\n", saldoInseguro, totalGoroutines)
	fmt.Printf("CON Mutex (Orden): %d  (¡Perfecto!)\n", saldoSeguro)

	/* 
		Sin mutex dará un valor nada que ver. Sucede porque dos goroutinas se ejecutan a la vez. Cuando van a hacer
		la suma, deben leer el valor actual. Como se ejecutan a la vez, leeran el mismo valor, le sumarán uno y guardarán
		el valor que calcularon.

		Con mutex la variable se bloquea, solo se puede leer una vez por cada goroutina. Eso asegura que solo una obtenga
		el valor actual y lo modifique.

		IMPORTANTE: Go puede detectar si hay una condición de carrera. Debes ejecutar el código así: go run -race nombre-archivo.go
		El compilador mostrará una alerta roja gigante detallando exactamente qué líneas de código entraron en conflicto en la versión
		sin mutex.
	*/
}