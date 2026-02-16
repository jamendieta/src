package main

func Sumar(a, b int) int {
	return a + b
}

func Greater(a, b int) int {
	if a > b {
		return a
	} else {
		return b
	}
}

func fibonacci(n int) int {
	if n <= 1 {
		return n
	}
	return fibonacci(n-1) + fibonacci(n-2)
}
