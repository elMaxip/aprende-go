package main

import (
	"context"
	"fmt"
)

/*
	context.withValue permite transportar datos específicos a través de toda la cadena de ejecución de una petición.
	En este ejemplo, si no se usará withValue y se pasaran como argumentos en las funciones, posiblemente el valor
	se pise entre cada función.
*/

// Definimos un tipo propio para la clave del contexto (evita colisiones con otras librerías)
type ctxKey string

const claveRequestID ctxKey = "reqID"

func guardarEnBaseDatos(ctx context.Context) {
	// Extraemos el valor de forma segura del contexto que viajó hasta aquí
	if id, ok := ctx.Value(claveRequestID).(string); ok {
		fmt.Printf("[DB LOG] Guardando datos para la petición: %s\n", id)
	}
}

func controladorWeb(id string) {
	// Creamos un contexto base (en un servidor real usarías el de la petición http)
	ctx := context.Background()

	// Guardamos el ID dentro del contexto de ESTA petición
	ctxConValor := context.WithValue(ctx, claveRequestID, id)

	// Lo pasamos a las capas inferiores
	guardarEnBaseDatos(ctxConValor)
}

func main() {
    // Ambas ejecuciones corren de forma segura e independiente
    go controladorWeb("ABC-123") 
    go controladorWeb("XYZ-789")
}