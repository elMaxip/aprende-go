package main

var x int = 10 // Válido en cualquier lugar
var y = 20     // Tipo inferido como int

func main() {
	z := 30 // Declaración corta, solo dentro de funciones y solo se puede usar dentro de su scope
	print(z)
}
