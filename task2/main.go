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

func Status(err error) (int, string) {
	if err == nil {
		return 200, "OK"
	}

	var notFound *NotFoundError

	if errors.As(err, &notFound) {
		return 404, "Not Found"
	}

	var validation ValidationError

	if errors.As(err, &validation) {
		return 400, "Bad Request"
	}

	if errors.Is(err, ErrUnavailable) {
		return 409, "Conflict"
	}

	return 500, "Internal Server Error"
}

func checkWrong(ok bool) error {
	var e *NotFoundError

	if !ok {
		e = &NotFoundError{ID: 0}
	}

	return e
}

func checkRight(ok bool) error {
	if !ok {
		return &NotFoundError{ID: 0}
	}

	return nil
}

func main() {
	requests := []struct {
		id     int
		member string
	}{
		{1, "Aruzhan"},
		{1, "Dias"},
		{42, "Dias"},
		{2, ""},
	}

	for _, req := range requests {
		err := BorrowBook(req.id, req.member)

		code, message := Status(err)

		if err != nil {
			fmt.Printf(
				"borrow(%d, %q): %d %s: %v\n",
				req.id,
				req.member,
				code,
				message,
				err,
			)
		} else {
			fmt.Printf(
				"borrow(%d, %q): %d %s\n",
				req.id,
				req.member,
				code,
				message,
			)
		}
	}

	unknownErr := errors.New("something went wrong")

	code, message := Status(unknownErr)

	fmt.Printf("unknown error: %d %s\n", code, message)

	fmt.Println("checkWrong(true) == nil:", checkWrong(true) == nil)
	fmt.Println("checkRight(true) == nil:", checkRight(true) == nil)
}
