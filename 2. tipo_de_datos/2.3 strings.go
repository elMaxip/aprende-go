package main

/*
	Go divide las cadenas de texto en dos categorías según cómo se declaran:

	Raw String Literals: Se encierran entre acentos graves (`texto`). No interpretan caracteres
	de escape (como \n).Permiten escribir texto en múltiples líneas de forma literal.

	Interpreted String Literals: Se encierran entre comillas dobles ("texto").Sí interpretan
	caracteres de escape (por ejemplo, \n creará un salto de línea).Deben estar escritos en una
	sola línea de código.
*/

func main() {
	raw := `Hola \n Mundo`         // Imprime literalmente: Hola \n Mundo
	interpreted := "Hola \n Mundo" // Imprime "Hola" y "Mundo" en líneas diferentes
}
