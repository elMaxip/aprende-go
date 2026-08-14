package main

import "fmt"

/*
	En lugar de usar la herencia tradicional de la programación
	orientada a objetos (class Empleado extends Persona), Go
	utiliza la composición mediante structs embebidos.

	Embeber significa meter un struct dentro de otro sin darle un nombre
	de campo. Al hacer esto, el struct externo "hereda" automáticamente
	todos los campos y métodos del struct interno.
*/

type Direccion struct {
    Ciudad string
    Pais   string
}

type Empleado struct {
    Nombre    string
    Sueldo    float64
    Direccion // Struct Embebido. No tiene un nombre de variable asociado.
}

func main() {
    // Inicialización del struct embebido
    emp := Empleado{
        Nombre: "Carlos",
        Sueldo: 2500.50,
        Direccion: Direccion{
            Ciudad: "Santiago",
            Pais:   "Chile",
        },
    }

    // Promoción de campos: Puedes acceder a los campos internos DIRECTAMENTE
    // No necesitas escribir emp.Direccion.Ciudad
    fmt.Println(emp.Ciudad) // Imprime: Santiago
    fmt.Println(emp.Pais)   // Imprime: Chile

    // La ruta completa sigue estando disponible si hay colisión de nombres
    fmt.Println(emp.Direccion.Ciudad) 
}
