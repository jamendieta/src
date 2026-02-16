package main

import "testing"

func TestSumar(t *testing.T) {
	// resultado := Sumar(2, 3)
	// if resultado != 5 {
	// 	t.Errorf("Sumar(2, 3) = %d; se esperaba 5", resultado)
	// }

	cases := []struct {
		a, b, expected int
	}{
		{2, 3, 5},
		{0, 0, 0},
		{-1, -1, -2},
		{-1, 1, 0},
	}
	for _, c := range cases {
		resultado := Sumar(c.a, c.b)
		if resultado != c.expected {
			t.Errorf("Sumar(%d, %d) = %d; se esperaba %d", c.a, c.b, resultado, c.expected)
		}
	}
}

func TestGreater(t *testing.T) {
	cases := []struct {
		a, b, c int
	}{
		{2, 3, 3},
		{3, 2, 3},
		{0, 0, 0},
		{-1, -2, -1},
		{-2, -1, -1},
	}
	for _, c := range cases {
		resultado := Greater(c.a, c.b)
		if resultado != c.c {
			t.Errorf("Greater(%d, %d) = %v; se esperaba %v", c.a, c.b, resultado, c.c)
		}
	}
}

func TestFibonacci(t *testing.T) {
	cases := []struct {
		n        int
		expected int
	}{
		{0, 0},
		{1, 1},
		{2, 1},
		{3, 2},
		{4, 3},
		{40, 102334155},
	}
	for _, c := range cases {
		resultado := fibonacci(c.n)
		if resultado != c.expected {
			t.Errorf("fibonacci(%d) = %d; se esperaba %d", c.n, resultado, c.expected)
		}
	}
}
