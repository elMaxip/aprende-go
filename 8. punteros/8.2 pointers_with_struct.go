package main

import "fmt"

/*
	Cuando pasas un struct pesado a una función, Go por defecto
	hace una copia completa de toda la estructura (lo cual gasta
	memoria y procesador). Para evitarlo, pasamos un puntero al struct.

	Además, Go nos regala un atajo visual hermosísimo. En lenguajes
	como C, para acceder a un campo mediante un puntero usas ->. En Go,
	usas el mismo punto . de siempre y el lenguaje desreferencia el
	puntero de forma automática.
*/

type Persona struct {
    Nombre string
    Edad   int
}

// Recibe un PUNTERO a Persona (*Persona)
func celebrarCumpleanos(p *Persona) {
    p.Edad++ // Atajo de Go: No hace falta escribir (*p).Edad++
}

func main() {
    amigo := Persona{Nombre: "Lucas", Edad: 25}
    
    // Le pasamos la dirección de memoria usando &
    celebrarCumpleanos(&amigo)
    
    fmt.Println(amigo.Edad) // Imprime: 26 (El valor original cambió)
}
