package main

import (
	"errors"
	"fmt"
	"strings"
)

type Book struct {
	ID        int
	Title     string
	Available bool
}

var catalog = []Book{
	{ID: 1, Title: "Go Basics", Available: true},
	{ID: 2, Title: "Web APIs", Available: false},
}

type NotFoundError struct {
	ID int
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("book %d not found", e.ID)
}

type ValidationError struct {
	Field, Problem string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("invalid %s: %s", e.Field, e.Problem)
}

var ErrUnavailable = errors.New("book is not available")

func FindBook(id int) (*Book, error) {
	for i := range catalog {
		if catalog[i].ID == id {
			return &catalog[i], nil
		}
	}
	return nil, &NotFoundError{ID: id}
}

func BorrowBook(id int, member string) error {
	if strings.TrimSpace(member) == "" {
		return ValidationError{Field: "member", Problem: "must not be empty"}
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

	var valErr ValidationError
	if errors.As(err, &valErr) {
		return 400, "Bad Request"
	}

	if errors.Is(err, ErrUnavailable) {
		return 409, "Conflict"
	}

	return 500, "Internal Server Error"
}

// checkWrong returns a typed nil pointer (*NotFoundError(nil)) wrapped in an error interface.
// In Go, an interface value consists of (type, value) and equals nil only when BOTH are nil.
// Because the type here is *NotFoundError (not nil), checkWrong(true) == nil is false.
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

func tryBorrow(id int, member string) {
	err := BorrowBook(id, member)
	code, msg := Status(err)
	if err != nil {
		fmt.Printf("borrow(%d, %q): %d %s: %v\n", id, member, code, msg, err)
	} else {
		fmt.Printf("borrow(%d, %q): %d %s\n", id, member, code, msg)
	}
}

func main() {
	tryBorrow(1, "Aruzhan")
	tryBorrow(1, "Dias")
	tryBorrow(42, "Dias")
	tryBorrow(2, "   ")

	code, msg := Status(errors.New("something went wrong"))
	fmt.Printf("unknown error: %d %s\n", code, msg)

	fmt.Println("checkWrong(true) == nil:", checkWrong(true) == nil)
	fmt.Println("checkRight(true) == nil:", checkRight(true) == nil)
}
