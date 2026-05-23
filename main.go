package main

import (
	borrarpantalla "GOLANG/Func"
	calcula "GOLANG/Func"
	"fmt"
	"time"
)

func main() {
	var opcion int = 0
	var num1 float32 = 0
	var num2 float32 = 0
	var resultado float32 = 0
	
	borrarpantalla.LimpiarPantalla()
	for opcion != 5 {
		
		borrarpantalla.LimpiarPantalla()
		fmt.Println("1.-Sumar\n2.-Restar\n3.-Raiz\n5.-Salir")
		fmt.Scanln(&opcion)
		borrarpantalla.LimpiarPantalla()	
		switch opcion {
			case 1:
				fmt.Println("Indique primer número")
				fmt.Scanln(&num1)
				fmt.Println("Indique segundo número")
				fmt.Scanln(&num2)
				resultado=float32(calcula.Add(num1,num2))
				fmt.Println("La suma es: ",resultado)
				time.Sleep(40000)
			case 2:
				fmt.Println("Indique primer número")
				fmt.Scanln(&num1)
				fmt.Println("Indique segundo número")
				fmt.Scanln(&num2)
				resultado=float32(calcula.Resta(num1,num2))
				fmt.Println("La suma es: ",resultado)
			case 3:
				fmt.Println()
		}
	}
}
