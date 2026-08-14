package main

import "fmt"

/*
	Su uso está desaconsejado. Crea "código espagueti" difícil de leer y mantener.
	Te permite saltar de forma abrupta a cualquier etiqueta dentro de la misma función.
*/

func main() {
	i := 0
AquiComienza: // Esto es una etiqueta
    fmt.Println(i)
    i++
    if i < 3 {
        goto AquiComienza // Regresa de forma manual a la etiqueta
    }
}