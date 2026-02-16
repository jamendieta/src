package main

import "library/animal"

func main() {

	// var myBook = book.Book{
	// 	Title:  "Mody Dick",
	// 	Author: "Herman Melville",
	// 	Pages:  1,
	// }
	// myBook := book.NewBook("Moby Dick", "Herman Melville", 1)
	// myBook.PrintInfo()
	// myBook.SetTitle("Cien años de soledad")
	// fmt.Println(myBook.GetTitle())

	// textBook := book.NewTextBook("Go Programming", "John Doe", 300, "Tech Books Publishing", "Beginner")
	// textBook.PrintInfo()

	// book.PrintBookInfo(myBook)
	// book.PrintBookInfo(textBook)

	miPerro := animal.Perro{Nombre: "Firulais"}
	miGato := animal.Gato{Nombre: "Michi"}
	animal.HacerSonido(&miPerro)
	animal.HacerSonido(&miGato)

	animales := []animal.Animal{
		&animal.Perro{Nombre: "Firulais"},
		&animal.Gato{Nombre: "Michi"},
		&animal.Perro{Nombre: "Bobby"},
		&animal.Gato{Nombre: "Luna"},
	}
	for _, a := range animales {
		animal.HacerSonido(a)
	}
}
