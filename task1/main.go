package main

import (
	"fmt"
	"strings"
)

var depth int

// When we write "defer trace(name)()", Go evaluates trace(name) right away
// to get the function that will be deferred. That is why trace(name) runs
// at the start of the function (printing "-> ..."), while the returned function
// runs only when the enclosing function exits (printing "<- ...").
func trace(name string) func() {
	fmt.Printf("%s-> %s\n", strings.Repeat("  ", depth), name)
	depth++
	return func() {
		depth--
		fmt.Printf("%s<- %s\n", strings.Repeat("  ", depth), name)
	}
}

func fib(n int) int {
	defer trace(fmt.Sprintf("fib(%d)", n))()
	if n <= 1 {
		return n
	}
	return fib(n-1) + fib(n-2)
}

func copyBook(id int) (status string) {
	defer trace(fmt.Sprintf("copyBook(%d)", id))()
	defer func() {
		status += " (cleanup done)"
	}()

	fmt.Println("  open source")
	defer fmt.Println("  close source")

	if id <= 0 {
		return "invalid id"
	}

	fmt.Println("  open target")
	defer fmt.Println("  close target")

	return "copied"
}

func main() {
	res := fib(3)
	fmt.Println("fib(3) =", res)

	fmt.Println("status:", copyBook(7))
	fmt.Println("status:", copyBook(0))
}
