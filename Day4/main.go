// **Day 4 (2025-09-17 - Wednesday): Go: Functions & Error Handling** _Write reusable functions, understand multiple return values. Learn Go-style errors as values. Practice defer/panic/recover._

package main

import (
	"fmt"
	"errors"
)

// greet is a simple function with no parameters and no return values.
func greet() {
	fmt.Println("Hello from the greet function!")
}

// add takes two integers and returns their sum.
func add(a int, b int) int {
	return a + b
}

// swap takes two strings and returns them in reversed order.
// It demonstrates multiple return values.
func swap(a, b string) (string, string) {
	return b, a
}

// split takes an integer and splits it into two parts.
// It demonstrates named return values.
func split(sum int) (x, y int) {
	x = sum * 4 / 9
	y = sum - x
	return
}

func main() {
	fmt.Println("--- Day 4: Functions & Error Handling ---")

	fmt.Println("\n--- Basic Functions ---")
	greet()

	fmt.Println("\n--- Functions with Parameters & Return Values ---")
	sum := add(42, 13)
	fmt.Println("Sum:", sum)

	fmt.Println("\n--- Functions with Multiple Return Values ---")
	a, b := swap("hello", "world")
	fmt.Println("Swapped:", a, b)

	fmt.Println("\n--- Functions with Named Return Values ---")
	x, y := split(17)
	fmt.Println("Split 17:", x, y)

	fmt.Println("\n--- Error Handling ---")
	// In Go, it's idiomatic to communicate errors via an explicit,
	// separate return value. This contrasts with exceptions in other languages.

	// Example 1: Returning an error from a function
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

	// Example 2: Custom Error Types
	err = customErrorFunc(12)
	if err != nil {
		var myErr *MyError
		// errors.As is used to check if an error is of a specific custom type.
		if errors.As(err, &myErr) {
			fmt.Println("Custom Error Caught!")
			fmt.Println("Value:", myErr.Value)
			fmt.Println("Message:", myErr.Message)
		} else {
			fmt.Println("An unknown error occurred")
		}
	}

	fmt.Println("\n--- Defer ---")
	// A defer statement defers the execution of a function until the surrounding function returns.
	// The deferred call's arguments are evaluated immediately, but the function call is not executed until the surrounding function returns.
	// Deferred functions are pushed onto a stack. When a function returns, its deferred calls are executed in last-in-first-out order.
	deferExample()

	fmt.Println("\n--- Panic & Recover ---")
	// Panic is a built-in function that stops the ordinary flow of control and begins panicking.
	// When the function F calls panic, execution of F stops, any deferred functions in F are executed normally, and then F returns to its caller.
	// To the caller, F then behaves like a call to panic. The process continues up the stack until all functions in the current goroutine have returned, at which point the program crashes.
	// Panics can be recovered by a call to the built-in function recover.
	// Recover is only useful inside deferred functions. During a normal execution, a call to recover will return nil and have no other effect.
	// If the current goroutine is panicking, a call to recover will capture the value given to panic and resume normal execution.
	recoveredPanic()
	fmt.Println("Program continues after panic was recovered.")
}

// divide returns an error if the denominator is zero.
func divide(a, b float64) (float64, error) {
	if b == 0 {
		// errors.New creates a basic error message.
		return 0, errors.New("cannot divide by zero")
	}
	return a / b, nil
}

// MyError is a custom error type.
type MyError struct {
	Value   int
	Message string
}

// Error implements the error interface for MyError.
func (e *MyError) Error() string {
	return fmt.Sprintf("value %d: %s", e.Value, e.Message)
}

// customErrorFunc returns a custom error.
func customErrorFunc(val int) error {
	if val > 10 {
		return &MyError{
			Value:   val,
			Message: "value is too high",
		}
	}
	return nil
}

func deferExample() {
	fmt.Println("Defer example started.")
	defer fmt.Println("This is the first deferred call (executes last).")
	defer fmt.Println("This is the second deferred call.")
	defer fmt.Println("This is the third deferred call (executes first).")
	fmt.Println("Defer example finished.")
}

func panicExample() {
	fmt.Println("About to panic!")
	// We pass an error to panic. This is a common use case.
	panic(errors.New("something went wrong"))
	// This line will not be executed.
	fmt.Println("This will not be printed.")
}

func recoveredPanic() {
	defer func() {
		// recover() is used to regain control of a panicking goroutine.
		if r := recover(); r != nil {
			fmt.Println("Recovered from panic:", r)
		}
	}()
	panicExample()
}
