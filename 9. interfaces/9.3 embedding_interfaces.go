package main

import "fmt"

/*
	El embedding de interfaces (o composición) es la forma en que Go permite
	"juntar" o fusionar varias interfaces pequeñas para crear una interfaz
	más grande y completa.

	En Go no existe la herencia, para solventar esto usa la composición.
*/

type Lector interface {
	Leer() string
}

type Escritor interface {
	Escribir(datos string)
}

// Al poner Lector y Escritor adentro, Almacenador copia automáticamente sus métodos
type Almacenador interface {
	Lector
	Escritor
}

// Una estructura concreta
type Archivo struct {
	contenido string
}

// Cumple con Lector
func (f *Archivo) Leer() string {
	return f.contenido
}

// Cumple con Escritor
func (f *Archivo) Escribir(datos string) {
	f.contenido = datos
}

// Esta función pide la interfaz compuesta
func Procesar(a Almacenador) {
	a.Escribir("Hola desde Go!")
	fmt.Println(a.Leer())
}

func main() {
	miArchivo := &Archivo{}

	// Funciona porque 'Archivo' tiene tanto Leer() como Escribir()
	Procesar(miArchivo)
}
