package main

import "fmt"

/*
	Se usa cuando la interfaz puede recibir múltiples tipos distintos de
	datos y quieres reaccionar de forma diferente según el caso. Es como
	un switch normal, pero evalúa tipos en lugar de valores
*/

func procesarDato(caja any) {
	// El switch revisa qué tipo de dato hay oculto dentro de 'caja'
	switch v := caja.(type) {
	case int:
		// Dentro de este caso, 'v' es automáticamente de tipo int
		fmt.Printf("Es un entero. Multiplicado por 2: %d\n", v*2)
	case string:
		// Dentro de este caso, 'v' es automáticamente de tipo string
		fmt.Printf("Es un texto. Su longitud es: %d\n", len(v))
	case bool:
		fmt.Printf("Es un booleano. Su valor es: %t\n", v)
	default:
		fmt.Println("Tipo desconocido.")
	}
}

func main() {
	procesarDato(50)       // Es un entero. Multiplicado por 2: 100
	procesarDato("Gopher") // Es un texto. Su longitud es: 6
	procesarDato(true)     // Es un booleano. Su valor es: true
}
