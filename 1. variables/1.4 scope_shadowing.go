package main

/*
	Scope (Alcance): Define el bloque de código {} donde una variable
	existe y es visible (bloque de función, bloque de if, bloque de
	paquete).

	Shadowing (Sombreado): Ocurre cuando declaras una nueva variable
	con el mismo nombre dentro de un bloque interno. La variable
	interna "oculta" a la externa temporalmente dentro de ese bloque.
*/

var numero = 10 // Scope de paquete o función externa

func main() {
	// Shadowing: creamos otra variable 'numero' en este scope interno
	numero := 5
	println(numero) // Imprime 5, no 10
}
