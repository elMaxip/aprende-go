package main

/*
	const define valores constantes.
	iota es un generador de consecutivos automáticos. Se
	usa dentro de bloques const (útil para crear enumeraciones).
	Empieza en 0 e incrementa de 1 en 1 en cada línea.
*/

const Pi = 3.1416

const (
	Lunes     = iota // 0
	Martes           // 1
	Miercoles        // 2
)

func main() {
	print(Martes)
}
