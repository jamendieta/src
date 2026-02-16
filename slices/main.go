package main

import (
	"fmt"
)

func main() {
	//var matriz = [5]int{10, 20, 30, 40, 50}
	var matriz = [...]int{10, 20, 30, 40, 50}
	fmt.Println(matriz)
	fmt.Println(matriz[3])

	for i := 0; i < len(matriz); i++ {
		fmt.Println(matriz[i])
	}

	for i := range len(matriz) {
		fmt.Println(matriz[i])
	}

	for index, value := range matriz {
		fmt.Printf("indice: %d, valor %d\n", index, value)
	}

	var matrizBi = [3][3]int{{1, 2, 3}, {10, 20, 30}, {13, 22, 33}}

	for i := range len(matrizBi) {
		for j := range len(matrizBi) {
			fmt.Println(matrizBi[i][j])
		}
	}

	//Slices
	numbers := []string{"domingo", "lunes", "martes", "miercoles", "jueves", "viernes", "sabado"}
	fmt.Println(numbers)

	numbersSlice := numbers[0:5]

	fmt.Println(numbersSlice)

	newNumberSlice := append(numbersSlice, "otro dia")

	fmt.Println(newNumberSlice)

	newNumberSlice2 := append(numbersSlice[:2], numbersSlice[3:]...)

	fmt.Println(newNumberSlice2)

	fmt.Println(len(numbersSlice))
	fmt.Println(cap(numbersSlice))

	nombres := make([]string, 5, 10)
	nombres[0] = "Jimmy"
	fmt.Println(nombres)

	slice1 := []int{1, 2, 3, 4, 5}
	slice2 := make([]int, 5)

	copy(slice2, slice1)
	fmt.Println(slice1)
	fmt.Println(slice2)

	//maps

	colors := map[string]string{
		"rojo":  "#FF0000",
		"verde": "#00FF00",
	}

	if valor, ok := colors["blanco"]; ok == true {
		fmt.Println(ok)
		fmt.Println(valor)
	} else {
		fmt.Println("No existe")
	}

	fmt.Println(colors["rojo"])
	delete(colors, "rojo")
	fmt.Println(colors)

	for clave, valor := range colors {
		fmt.Printf("Clave %s, valor %s\n", clave, valor)
	}
	var p Persona
	p.nombre = "Jimmy"
	p.edad = 32
	fmt.Println(p)

	p2 := Persona{"Jimmy", 31}
	fmt.Println(p2)

	var x int = 10
	var z *int = &x

	fmt.Println(&x)
	fmt.Println(z)
	editar(&x)
	fmt.Println(x)

	p3 := Persona{"Jimmy", 32}
	p3.diHola()
}

type Persona struct {
	nombre string
	edad   int
}

// metodo de la estructura persona
func (p *Persona) diHola() {
	fmt.Println("Hola ", p.nombre)
}

func editar(x *int) {
	*x = 20
}
