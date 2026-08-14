package main

import "fmt"

/*
	Un puntero es simplemente una variable que guarda la dirección de
	memoria de otra variable, en lugar de guardar un valor común.

	Operadores:
	- & (operador de dirección): Te da la dirección de memoria de una
	variable. Se lee como "la dirección de"

	- * (Operador de desreferenciación): Se coloca antes de una variable
	de tipo puntero para acceder o modificar el valor real que está
	guardado en esa dirección. Se lee como "el valor en".
*/



func main() {
    numero := 42
    
    // El tipo de un puntero a un entero se escribe como *int
    var puntero *int = &numero // Guardamos la dirección de 'numero'

    fmt.Println(puntero)  // Imprime la dirección de memoria (ej. 0xc000014088)
    fmt.Println(*puntero) // Imprime el valor real: 42

    // Modificar el valor original a través del puntero
    *puntero = 99
    fmt.Println(numero)   // ¡Ahora 'numero' vale 99!
}
