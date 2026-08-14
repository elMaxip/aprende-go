package main

import "fmt"

/*
	Go soporta funciones de primera clase, lo que significa que una
	función puede retornar otra función. Un closure es una función
	anónima que "recuerda" y tiene acceso a las variables del bloque
	externo que la creó, incluso después de que ese bloque haya terminado.
*/

func crearContador() func() int {
    i := 0 // Esta variable queda "atrapada" en el closure
    return func() int {
        i++
        return i
    }
}

func main() {
    contador := crearContador()
    fmt.Println(contador()) // Imprime: 1
    fmt.Println(contador()) // Imprime: 2 (mantiene el estado de 'i')
}
