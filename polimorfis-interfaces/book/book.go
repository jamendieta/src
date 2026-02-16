package book

import "fmt"

// type Book struct {
// 	Title  string
// 	Author string
// 	Pages  int
// } // public struct
type Printable interface {
	PrintInfo()
}

func PrintBookInfo(p Printable) {
	p.PrintInfo()
}

type Book struct {
	title  string
	author string
	pages  int
}

func NewBook(title string, author string, pages int) *Book {
	return &Book{
		title:  title,
		author: author,
		pages:  pages,
	}
}

func (b *Book) SetTitle(title string) {
	b.title = title
}
func (b *Book) GetTitle() string {
	return b.title
}

func (b *Book) PrintInfo() {
	fmt.Printf("Title: %s Author: %s Pages: %d \n", b.title, b.author, b.pages)
}

type TextBook struct {
	Book
	editorial string
	level     string
}

func NewTextBook(title string, author string, pages int, editorial string, level string) *TextBook {
	return &TextBook{
		Book: Book{
			title:  title,
			author: author,
			pages:  pages,
		},
		editorial: editorial,
		level:     level,
	}
}

func (tb *TextBook) PrintInfo() {
	fmt.Printf("Title: %s Author: %s Pages: %d Editorial: %s Level: %s \n", tb.title, tb.author, tb.pages, tb.editorial, tb.level)
}
