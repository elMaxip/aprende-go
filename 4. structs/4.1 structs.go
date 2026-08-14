package main

import "fmt"

/*
	Un struct (estructura) es una colección de campos (propiedades o atributos)
	agrupados bajo un mismo nombre. Piensa en él como un molde para crear tus
	propios tipos de datos personalizados.
*/

/*
	Definir el molde: se usa type y struct. Si un atributo empieza con mayusculas,
	ese atributo será público y cualquier paquete incluyendo librerias externas
	podrán verlo y usarlo. Si empieza con minusculas será privado.
*/
type Persona struct {
	Nombre string
	edad int
	Activo bool
}

func main() {
	// Crear una instancia
	p1 := Persona{
		Nombre: "John Doe",
		edad: 28,
		Activo: true,
	}

	// Acceder
	fmt.Println(p1.Nombre)

	// Modificar
	p1.edad = 21
	fmt.Println(p1.edad)
}