package main

import "fmt"

/*
	Los strings en Go no se pueden cambiar (son inmutables) y guardan
	texto codificado en UTF-8. UTF-8 es un sistema donde un carácter
	puede ocupar desde 1 hasta 4 bytes. Las letras normales en inglés
	(como 'A', 'b') ocupan 1 byte. Pero los caracteres con tildes ('á'),
	eñes ('ñ') o emojis ('🚀') ocupan 2 o más bytes.2
*/

/*
	Como son inmutables, no puedes modificar una letra de un string
	directamente. Si intentas hacer esto, Go te dará un error de compilación:
*/

var text = "Gato"
/* text[0] = 'M' // ERROR */

/* 
	Cualquier operación (como concatenar con + o usar funciones de reemplazo) 
	lo que hace es tomar el texto viejo, copiarlo en un nuevo lugar de la memoria 
	RAM y entregarte un string completamente nuevo.

	Hay dos formas de recorrer o leer un string, y dan resultados muy diferentes si
	usas caracteres especiales:

	- Por Bytes (Usando índices [] o un for clásico): Accedes directamente a los bytes 
	individuales. Si el carácter ocupa más de un byte, lo romperás.

	- Por Runas (Usando for range): Una runa (rune) en Go es un alias para un número 
	de 32 bits que representa un carácter Unicode completo (un "punto de código"). El 
	for range es inteligente: decodifica el UTF-8 automáticamente y te devuelve el 
	carácter completo, sin importar cuántos bytes ocupe.
*/

func main() {
	palabra := "Piña"

	// 1. Recorrer por BYTES (índices):
	fmt.Println(len(palabra)) // Imprime 5, no 4 porque la 'ñ' ocupa 2 bytes.
	fmt.Printf("%c\n", palabra[2]) // Imprime un carácter extraño (el primer byte de la ñ)

	// 2. Recorrer por RUNAS (for range):
	for posicion, runa := range palabra {
		fmt.Printf("Posición: %d, Carácter: %c\n", posicion, runa)
	}
	/* Imprime correctamente:
	Posición: 0, Carácter: P
	Posición: 1, Carácter: i
	Posición: 2, Carácter: ñ  <-- Detecta la ñ completa
	Posición: 4, Carácter: a  <-- ¡Se salta la posición 3 porque la ñ usó dos bytes!
	*/

	// Puedes transformar un string a un slice de bytes y viceversa:
	texto := "Hola"
	misBytes := []byte(texto) // Convierte a slice de bytes: [72, 111, 108, 97]

	// Ahora que es un slice, ¡SÍ puedes modificarlo!
	misBytes[0] = 'M' 

	nuevoTexto := string(misBytes) // Convierte de vuelta a string: "Mola"

	// El problema con esto es que hace una copia completa, por ende si pesa mucho será muy costoso.

	/* 
		Saber todo esto permite escribir mejor código. Go ofrece herramientas como strings.Builder para
		reemplazar operadores como "+".
	*/
}
