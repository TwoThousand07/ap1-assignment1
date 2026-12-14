package main

import (
	"errors"
	"fmt"
)

// Custom error for missing books
type NotFoundError struct {
	ID int
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("book %d not found", e.ID)
}

// Custom error for invalid input
type ValidationError struct {
	Field   string
	Problem string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Problem)
}

// Sentinel error
var ErrUnavailable = errors.New("book is not available")

type Book struct {
	ID        int
	Available bool
}

var books = []Book{
	{ID: 1, Available: true},
	{ID: 2, Available: false},
}

func FindBook(id int) (*Book, error) {
	for i := range books {
		if books[i].ID == id {
			return &books[i], nil
		}
	}

	return nil, &NotFoundError{ID: id}
}

func BorrowBook(id int, member string) error {
	if member == "" {
		return ValidationError{
			Field:   "member",
			Problem: "must not be empty",
		}
	}

	book, err := FindBook(id)

	if err != nil {
		return fmt.Errorf("borrow book %d: %w", id, err)
	}

	if !book.Available {
		return fmt.Errorf("borrow book %d: %w", id, ErrUnavailable)
	}

	book.Available = false

	return nil
}

func main() {
}
