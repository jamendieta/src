package main

import (
	"fmt"

	"golang.org/x/exp/constraints"
)

// func printList(list ...interface{}) {
// 	for _, value := range list {
// 		fmt.Println(value)
// 	}
// }

func printList(list ...any) {
	for _, value := range list {
		fmt.Println(value)
	}
}

// func Sum[T Numbers](nums ...T) T { //[T int] restriccion arbitraria, se puede usar cualquier tipo de dato,  ~int -> type integer int
// 	var total T
// 	for _, num := range nums {
// 		total += num
// 	}

// 	return total
// }

func Sum[T constraints.Integer | constraints.Float | constraints.Complex](nums ...T) T { //[T int] restriccion arbitraria, se puede usar cualquier tipo de dato,  ~int -> type integer int
	var total T
	for _, num := range nums {
		total += num
	}

	return total
}

type integer int

type Numbers interface {
	~int | ~float64 | ~float32 | ~uint
}

func Includes[T comparable](list []T, value T) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

func Filter[T constraints.Ordered](list []T, callback func(T) bool) []T {
	result := make([]T, 0, len(list))
	for _, item := range list {
		if callback(item) {
			result = append(result, item)
		}
	}
	return result
}

type Product[T uint | string] struct {
	Id    T
	Name  string
	Price float64
}

func main() {
	//printList(1, 5, 7, 34, "asdf", 3)
	fmt.Println(Sum(3, 4, 63, 2, 2.3))

	var num1 integer = 100
	fmt.Println(Sum(3, 4, 63, 6, 2.3))
	fmt.Println(Sum(num1))

	strings := []string{"hola", "mundo", "golang"}
	numbers := []int{1, 2, 3, 4, 5}

	fmt.Println(Includes(strings, "golang"))
	fmt.Println(Includes(strings, "python"))
	fmt.Println(Includes(numbers, 3))
	fmt.Println(Includes(numbers, 6))

	fmt.Println(Filter(numbers, func(n int) bool {
		return n > 3
	}))

	fmt.Println(Filter(strings, func(n string) bool {
		return n > "hola"
	}))

	product1 := Product[uint]{Id: 1, Name: "Laptop", Price: 999.99}
	product2 := Product[string]{Id: "asdfasd", Name: "Laptop", Price: 999.99}
	fmt.Println(product1)
	fmt.Println(product2)
}
