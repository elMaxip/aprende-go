package main

import "fmt"

/*
	Los mapas y slices ya se comportan como punteros por defecto.
*/

// Modificará el mapa y slice, pero fijate como no se usa ningún operador de puntero
func modificarColecciones(unMapa map[string]int, unSlice []int) {
    unMapa["clave"] = 100
    if len(unSlice) > 0 {
        unSlice[0] = 999
    }
}

func main() {
    m := map[string]int{"clave": 0}
    s := []int{1, 2, 3}

    modificarColecciones(m, s)

    fmt.Println(m["clave"]) // Imprime: 100
    fmt.Println(s[0])       // Imprime: 999
}
