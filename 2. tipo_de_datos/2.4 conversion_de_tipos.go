package main

/*
	Go nunca hace conversiones de tipo automáticas (implícitas), ni siquiera
	entre números similares (como un int y un int64). Debes hacer la conversión
	de forma explícita usando el tipo como si fuera una función: Tipo(variable).
*/

var entero int = 42
var decimal float64 = float64(entero) // Conversión explícita obligatoria

func main() {
	// total := entero + decimal // ¡ERROR DE COMPILACIÓN! No puedes sumar tipos distintos
	total := float64(entero) + decimal // ¡VÁLIDO! Ambos son float64
}
