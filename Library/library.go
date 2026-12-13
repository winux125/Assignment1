package library

import (
	"errors"
)

type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}
type Library struct {
	Books map[string]Book
}


func InitializeLibrary() *Library{
	return &Library{
		Books: make(map[string]Book),
	}
}
func (library *Library) AddBook(book Book) error {

	if book.ID == "" || book.Title == "" || book.Author == "" {
		return errors.New("invalid book data")
	}
	if _, exists := library.Books[book.ID]; exists {
		return errors.New("book already exists")
	}

	library.Books[book.ID] = book

	return nil
}

func (library *Library) BorrowBook(id string) error {
	book, exists := library.Books[id]
	if !exists {
		return errors.New("book not found")
	}
	if book.IsBorrowed {
		return errors.New("book is already borrowed.")

	}
	book.IsBorrowed = true
	library.Books[id] = book
	return nil
}
func (library *Library) ReturnBook(id string) error {
	book, exists := library.Books[id]

	if !exists {
		return errors.New("book not found")
	}
	if !book.IsBorrowed {
		return errors.New("book is not borrowed")
	}
	book.IsBorrowed = false
	library.Books[id] = book
	return nil
}
func (library *Library) ListAvailableBooks() []Book {
    var availableBooks []Book

    for _, book := range library.Books {
        if !book.IsBorrowed {
            availableBooks = append(availableBooks, book)
        }
    }

    return availableBooks
}
