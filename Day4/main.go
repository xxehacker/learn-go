// **Day 4 (2025-09-17 - Wednesday): Go: Functions & Error Handling** _Write reusable functions, understand multiple return values. Learn Go-style errors as values.

package main

import (
	"errors"
	"fmt"
)

// ! greet is a simple function with no parameters and no return values.
func greet() {
	fmt.Println("Hello from the greet function!")
}

// ! add takes two integers and returns their sum.
func add(a int, b int) int {
	return a + b
}

// ! takes 3 parameters and returns 2 values
func takes3(a int, b int, c int) int {
	return a + b
}

// ! swap takes two strings and returns them in reversed order.
// ! It demonstrates multiple return values.
func swap(a, b string) (string, string) {
	return b, a
}

// ! split takes an integer and splits it into two parts.
// ! It demonstrates named return values.
func split(sum int) (x, y int) {
	x = sum * 4 / 9
	y = sum - x
	return
}

// !* Error Handling
// ! In Go, errors are typically returned as a separate value from a function.
func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("cannot divide by zero")
	}
	return a / b, nil
}

func main() {
	fmt.Println("--- Day 4: Functions & Error Handling ---")

	fmt.Println("\n--- Basic Functions ---")
	greet()

	fmt.Println("\n--- Functions with Parameters & Return Values ---")
	sum := add(42, 13)
	fmt.Println("Sum:", sum)

	fmt.Println("\n--- Functions with Multiple Parameters ---")
	result := takes3(1, 2, 3)
	fmt.Println("Result:", result)

	fmt.Println("\n--- Functions with Multiple Return Values ---")
	a, b := swap("hello", "world")
	fmt.Println("Swapped:", a, b)

	fmt.Println("\n--- Functions with Named Return Values ---")
	x, y := split(17)
	fmt.Println("Split 17:", x, y)

	fmt.Println("\n--- Error Handling ---")

	//! Example 1: Handling errors come from a function that returns an error value (e.g., divide).
	result, err := divide(10, 2)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("10 / 2 =", result)
	}

	result, err = divide(10, 0)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("10 / 0 =", result)
	}

}
