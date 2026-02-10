package main

import "fmt"

func main() {
	add(1, 3, 6, 85)
	print(1, 1.2, "87")
	fmt.Println(factorial(5))

	func() {
		fmt.Println("anonyma function")
	}()

	saludo := func(name string) {
		fmt.Printf("anonyma function %s \n", name)
	}

	saludo("John")

	saludar("Jimmy", saludo)

	r1 := aplicar(duplicar, 5)
	r2 := aplicar(triplicar, 5)

	fmt.Println(r1)
	fmt.Println(r2)

	r3 := double(addOne, 5)
	fmt.Println(r3)

	nextInt := incrementar()
	fmt.Println(nextInt())
	fmt.Println(nextInt())
	fmt.Println(nextInt())
	fmt.Println(nextInt())
	fmt.Println(nextInt())
}

func print(datos ...interface{}) {
	for _, dato := range datos {
		fmt.Println(dato)
	}
}

func add(nums ...int) {
	var total int
	for _, num := range nums {
		total += num
	}
	fmt.Println(total)
}

func factorial(num int) int {
	if num == 0 {
		return 1
	}
	return num * factorial(num-1)
}

func saludar(name string, f func(string)) {
	f(name)
}

func aplicar(f func(int) int, num int) int {
	return f(num)
}

func duplicar(num int) int {
	return num * 2
}

func triplicar(num int) int {
	return num * 3
}

func double(f func(int) int, x int) int {
	return f(x * 2)
}

func addOne(x int) int {
	return x + 1
}

func incrementar() func() int { //puede guardar el estado de la variable i
	i := 0
	return func() int {
		i++
		return i
	}
}
