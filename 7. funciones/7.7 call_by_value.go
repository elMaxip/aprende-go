package main

import "fmt"

/*
	Todo en Go se pasa por valor. Cuando le pasas una variable a una
	función, Go hace una copia exacta de ese dato en memoria. Las
	modificaciones de la función no afectan a la variable original.
*/

func duplicar(x int) {
	x = x * 2 // Modifica solo la copia local
}

func main() {
	numero := 10
	duplicar(numero)
	fmt.Println(numero) // Sigue siendo 10
}
