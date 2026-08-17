package main

import (
	"context"
	"fmt"
	"time"
)

/*
	Ideal para detener procesos concurrentes inmediatamente si ocurre un error o si el usuario cancela la petición.
*/

func main() {
	// Creamos un contexto que se puede cancelar manualmente
	ctx, cancel := context.WithCancel(context.Background())
	
	// Nos aseguramos de liberar los recursos al terminar la función
	defer cancel()

	go func(ctx context.Context) {
		for {
			select {
			case <-ctx.Done():
				// Si el contexto se cancela, salimos de la goroutine
				fmt.Println("Goroutine: Proceso cancelado, deteniendo...")
				return
			default:
				fmt.Println("Goroutine: Trabajando...")
				time.Sleep(500 * time.Millisecond)
			}
		}
	}(ctx)

	time.Sleep(2 * time.Second)
	fmt.Println("Main: Cancelando el contexto...")
	cancel() // Ejecuta la cancelación
	
	time.Sleep(500 * time.Millisecond) // Espera corta para ver el resultado
}