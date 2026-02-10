package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
)

func main() {
	str := "123"
	num, err := strconv.Atoi(str)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println(num)

	result, err := divide(2, 0)
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(result)
	}

	//se agregan a una pila
	defer fmt.Println(3)
	defer fmt.Println(2)
	defer fmt.Println(1)

	file, err := os.Create("hola.txt")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer file.Close()

	_, err = file.Write([]byte("Hola Jimmy"))

	if err != nil {
		fmt.Println(err)
		//file.Close() defer
		return
	}
	//file.Close() defer

	// defer func() {
	// 	if r := recover(); r != nil {
	// 		fmt.Println(r)
	// 	}
	// }()
	// divide2(3, 1)
	// divide2(6, 2)
	// divide2(3, 0)
	// divide2(10, 5)

	// log.SetPrefix("main():")
	// log.Print("Este es un mensaje de registro")
	// log.Println("Otro mensaje")
	// log.Panic("Panic")
	// fmt.Println("No me veo por fatal detiene la app")
	// log.Fatal("falta")
	// fmt.Println("No me veo por fatal detiene la app")

	log.SetPrefix("main()")
	file2, err := os.OpenFile("info.log", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatal(err)
	}
	log.SetOutput(file2)
	log.Print("Soy log")
}

func validateZero(divisor int) {
	if divisor == 0 {
		panic("No se puede dividir por 0")
	}
}

func divide2(dividendo, divisor int) (int, error) {
	validateZero(divisor)
	return dividendo / divisor, nil
}

func divide(dividendo, divisor int) (int, error) {
	if divisor == 0 {
		return 0, errors.New("No se puede dividir entre 0")
	}
	return dividendo / divisor, nil
}
