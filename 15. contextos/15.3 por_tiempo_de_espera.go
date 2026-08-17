package main

import (
	"context"
	"fmt"
	"time"
)

/*
	Define una duración máxima (ej. 2 segundos) para que un proceso termine. Si pasa ese tiempo, se cancela automáticamente.
*/

func main() {
	// El contexto expirará automáticamente en 2 segundos
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	select {
	case <-time.After(3 * time.Second): // Simula un proceso lento de 3 segundos
		fmt.Println("Operación terminada con éxito")
	case <-ctx.Done():
		// Entra aquí a los 2 segundos porque el tiempo se agotó
		fmt.Println("Error:", ctx.Err()) // Imprime: context deadline exceeded
	}
}