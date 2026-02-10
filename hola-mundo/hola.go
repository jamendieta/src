package main

import (
	"fmt"
	"math"
	"strconv"

	"rsc.io/quote"
)

//var firstName, lastName, age = "Jimmy", "Mendieta", 32

const Pi float32 = 3.14

const (
	x = 100
	y = 0b1010
	z = 0o12
	w = 0xFF
)

const (
	Domingo = iota + 1 //inicia en cero la secuencia
	Lunes
	Martes
	Miercoles
	Jueves
	Viernes
	Sabado
)

func main() {
	fmt.Println("Hola Jimmy")
	fmt.Println(quote.Go())

	//declare variables
	//var firstName, lastName string
	//var age int

	// var (
	// 	firstName, lastName string
	// 	age                 int
	// )

	// firstName = "Jimmy"
	// lastName = "Mendieta"
	// age = 32

	// var (
	// 	firstName = "Jimmy"
	// 	lastName  = "Mendieta"
	// 	age       = 32
	// )

	//var firstName, lastName, age = "Jimmy", "Mendieta", 32

	firstName, lastName, age := "Jimmy", "Mendieta", 32

	age = 23

	fmt.Println(firstName, lastName, age)
	fmt.Println(Pi)
	fmt.Println(x, y, z, w)
	fmt.Println(Domingo, Lunes, Martes, Miercoles, Jueves, Viernes, Sabado)

	fmt.Println(math.MaxFloat32)

	fullname := "Jimmy Mendieta \t(alias \"Jimmy\")\n"
	fmt.Println((fullname))

	var a byte = 'a'
	fmt.Println(a)

	s := "hola"
	fmt.Println(s[0])

	var integer16 int16 = 50
	var integer32 int32 = 100
	fmt.Println((integer16 + int16(integer32)))

	n := 42
	ss := "100"
	i, _ := strconv.Atoi(ss)
	fmt.Println(i + i)

	ss = strconv.Itoa(n)
	fmt.Println(ss + ss)

	name := "Jimmy"
	ageValue := 32

	fmt.Printf("Hola me llamo %s tengo %d años \n", name, ageValue)

	greeting := fmt.Sprintf("Hola me llamo %s tengo %d años", name, ageValue)

	fmt.Println(greeting)

	var nameValue string
	var agev int

	fmt.Println("ingrese su nombre: ")
	fmt.Scanln(&nameValue)

	fmt.Println("ingrese su edad: ")
	fmt.Scanln(&agev)

	fmt.Printf("Hola me llamo %s tengo %d años \n", nameValue, agev)

	fmt.Printf("tipo nombre %T \n", nameValue)
	fmt.Printf("tipo edad %T  \n", agev)
}
