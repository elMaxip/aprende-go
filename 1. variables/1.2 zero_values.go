package main

/*
	Las variables nunca quedan con contenido basura en memoria. Si no reciben un valor al declararlas, reciben automáticamente su Zero Value:

	Números (int, float): 0 o 0.0
	Booleanos (bool): false
	Cadenas (string): "" (texto vacío)
	Punteros, slices, maps, interfaces: nil
*/

var i int    // Su valor es 0
var b bool   // Su valor es false
var s string // Su valor es ""
