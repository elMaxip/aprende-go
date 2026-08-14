package main

import "fmt"

/*
	El switch en Go es muy potente y seguro. A diferencia de lenguajes
	como C, JavaScript o Java, en Go no necesitas escribir break al
	final de cada caso. El programa ejecuta el caso que coincide y
	sale del switch automáticamente.
*/

func main() {
	dia := "Lunes"

	switch dia {
		case "Lunes", "Martes", "Miércoles", "Jueves", "Viernes":
			fmt.Println("Es un día laboral.") // Puedes agrupar múltiples opciones con comas
		case "Sábado", "Domingo":
			fmt.Println("¡Es fin de semana!")
		default:
			fmt.Println("Día no válido.")
	}

	/* 
		Si no le pasas ninguna variable al switch, este se comporta 
		como si estuviera evaluando condiciones verdaderas (switch 
		true). Esto te permite colocar evaluaciones lógicas en cada case.
	*/

	nota := 85

	switch {
		case nota >= 90:
			fmt.Println("Excelente (A)")
		case nota >= 80:
			fmt.Println("Muy bueno (B)")
		case nota >= 70:
			fmt.Println("Aprobado (C)")
		default:
			fmt.Println("Reprobado (F)")
	}

	/* 
		fallthrough: si por alguna razón arquitectónica necesitas que un 
		caso continúe hacia el siguiente
	*/

	numero := 10
	switch numero {
		case 10:
			fmt.Println("Es 10")
			fallthrough // Obliga a entrar al siguiente caso sin evaluar si es correcto
		case 20:
			fmt.Println("Esto también se imprimirá")
	}


}