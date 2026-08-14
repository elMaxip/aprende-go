package main

import "fmt"

/*
	Un método es una función que incluye un argumento adicional llamado receptor
	(receiver) ubicado entre la palabra func y el nombre del método
*/

type Circulo struct {
	Radio float64
}

// Método con receptor por puntero. Si recibe el puntero, modifica el valor original. Si recibe la copia, pues usa la copia.
func (c *Circulo) Area() float64 {
	return 3.1416 * c.Radio * c.Radio
}

func main() {
	circ := Circulo{Radio: 5}
	area := circ.Area()

	fmt.Println(area)
}
