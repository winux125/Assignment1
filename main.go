package main

import (
	"fmt"
	"github.com/winux125/Assignment1/Library"

)

func main() {
	lib := library.InitializeLibrary()
	book := library.Book{"1","Billy Milligian","C.",false}
	lib.AddBook(book)
	fmt.Println(lib.ListAvailableBooks())
	lib.BorrowBook("1")
	fmt.Println(lib.ListAvailableBooks())
	lib.ReturnBook("1")
	lib.ListAvailableBooks()
	fmt.Println(lib.ListAvailableBooks())
}
