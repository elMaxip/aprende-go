package main

import "fmt"

/* Reciben un numero variable de argumentos */

func sumarTodos(numeros ...int) int {
    total := 0
    for _, num := range numeros {
        total += num
    }
    return total
}

func main() {
    // Puedes pasarle la cantidad de números que quieras
    fmt.Println(sumarTodos(1, 2))       // Imprime 3
    fmt.Println(sumarTodos(5, 10, 15)) // Imprime 30
}
