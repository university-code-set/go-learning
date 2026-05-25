package main

import "fmt"

type Book struct {
	bookName string
	price int
	author string
}

type Library struct {
	total int
	books []*Book  // 存放指针的切片
}

func main() {
	var library = new(Library)
	library.total = 2
	var book1 = &Book{
		bookName: "Python入门",
		price: 100,
		author: "guido",
	}
	library.books = append(library.books, book1)
	fmt.Println(library.total)
	fmt.Println(library.books[0].bookName)
}
