package main

import "fmt"

/*
	panic detiene el programa abruptamente debido a un fallo crítico. recover detiene
	el pánico y permite al programa seguir vivo, pero solo funciona si se ejecuta
	dentro de una función diferida con defer.
*/

func miFuncionCritica() {
	// defer se ejecuta obligatoriamente al salir de la función, incluso si hay pánico
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("¡El sistema entró en pánico pero nos recuperamos! Motivo:", r)
		}
	}()

	fmt.Println("Iniciando tarea...")
	panic("Se perdió la conexión eléctrica del servidor simulado") // Lanza el pánico
	fmt.Println("Este código nunca se ejecutará")
}

func main() {
	miFuncionCritica()
	fmt.Println("El programa principal continúa a salvo gracias al recover.")
}
