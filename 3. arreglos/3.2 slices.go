package main

import "fmt"

/*
	Un slice (rebanada) en Go es una envoltura dinámica, flexible y ligera
	sobre un arreglo tradicional. A diferencia de los arreglos, los slices
	pueden cambiar de tamaño y son el estándar para manejar colecciones de
	datos en Go.

	La longitud (len) es el número de elementos actuales. La capacidad (cap)
	es el tamaño máximo que el arreglo subyacente puede albergar sin necesidad
	de asignar más memoria.

	Crecimiento automático: Cuando usas la función append() y superas la
	capacidad actual, Go crea automáticamente un nuevo arreglo subyacente más
	grande.

	Copia de datos: Go duplica los datos existentes en este nuevo
	bloque de memoria de forma transparente para el desarrollador.
*/

func main() {
	// ==========================================
	// 1. la función make() y Capacidad/Crecimiento
	// ==========================================
	fmt.Println("--- 1 y 2: make(), Capacidad y Crecimiento ---")
	
	// Creamos un slice con longitud 2 y capacidad 4
	slice := make([]int, 2, 4)
	slice[0] = 10
	slice[1] = 20

	fmt.Printf("Inicial:  Contenido=%v, Longitud=%d, Capacidad=%d\n", slice, len(slice), cap(slice))

	// Agregamos elementos dentro del límite de la capacidad (4)
	slice = append(slice, 30)
	slice = append(slice, 40)
	fmt.Printf("Lleno:    Contenido=%v, Longitud=%d, Capacidad=%d\n", slice, len(slice), cap(slice))

	// Crecimiento: superamos la capacidad de 4. Go duplicará la capacidad automáticamente.
	slice = append(slice, 50)
	fmt.Printf("Crece:    Contenido=%v, Longitud=%d, Capacidad=%d\n\n", slice, len(slice), cap(slice))


	// ==========================================
	// 2. Array to Slice Conversion (Arreglo a Slice)
	// ==========================================
	fmt.Println("--- 4: Conversión de Arreglo a Slice ---")
	
	arregloOriginal := [4]int{100, 200, 300, 400}
	
	// Convertimos el arreglo completo en un slice usando [:]
	nuevoSlice := arregloOriginal[:]
	
	fmt.Printf("Arreglo original: %v\n", arregloOriginal)
	fmt.Printf("Slice creado:     %v\n", nuevoSlice)
	
	// Comparten memoria. Si cambio el slice, cambia el arreglo original.
	nuevoSlice[0] = 999
	fmt.Printf("Arreglo modificado: %v (El elemento 0 cambió)\n\n", arregloOriginal)


	// ==========================================
	// 3. Slice to Array Conversion (Slice a Arreglo)
	// ==========================================
	fmt.Println("--- 3: Conversión de Slice a Arreglo ---")
	
	// Esta es otra forma de crear un slice. No se indica la longitud ni capacidad, pero go intuye que será de 3 en ambos
	unSlice := []string{"Go", "Python", "Java"}
	
	// Convertimos el slice en un arreglo de tamaño fijo (3)
	// Nota: El slice debe tener al menos la longitud del arreglo destino
	unArreglo := [3]string(unSlice)
	
	fmt.Printf("Slice de origen:  %v\n", unSlice)
	fmt.Printf("Arreglo creado:   %v\n", unArreglo)
}
