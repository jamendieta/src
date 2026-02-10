package main

import (
	"fmt"
	"runtime"
	"time"
)

func main() {
	t := time.Now()
	hora := t.Hour()

	if hora < 12 {
		fmt.Println("Mañana")
	} else if hora < 17 {
		fmt.Println("tarde")
	} else {
		fmt.Println("Noche")
	}

	if t2 := time.Now(); t2.Hour() < 12 {
		fmt.Println("Mañana")
	} else if t2.Hour() < 17 {
		fmt.Println("tarde")
	} else {
		fmt.Println("Noche")
	}

	os := runtime.GOOS

	switch os {
	case "windows":
		fmt.Println("windows")
	case "linux":
		fmt.Println("linux")
	case "mac":
		fmt.Println("mac")
	default:
		fmt.Println("Windows")
	}

	var i int
	//bucle infinito
	for i <= 10 {
		fmt.Println(i)
		i++
	}

	for j := 1; j < 10; j++ {
		fmt.Println(j)
		if j == 5 {
			break
		}
	}

	saludo := hello("Jimmy")
	fmt.Println(saludo)

	sum, mul := calc(2, 3)
	println("sum:", sum)
	println("mul:", mul)
}

func hello(name string) string {
	return "Hola," + name
}

func calc(a int, b int) (int, int) {
	sum := a + b
	mul := a * b

	return sum, mul
}

func calc2(a int, b int) (sum int, mul int) {
	sum = a + b
	mul = a * b

	return sum, mul
}
