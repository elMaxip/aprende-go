package main

import "fmt"

/* Las típicas funciones sin nombre como las que se usan en JS, Java, Kotlin, etc. */

func main() {
    // Definida y ejecutada inmediatamente
    func(texto string) {
        fmt.Println("Hola", texto)
    }("Mundo") // Estos paréntesis las ejecutan al instante
}
