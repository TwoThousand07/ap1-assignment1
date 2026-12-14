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

func main() {
}
