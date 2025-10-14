//! Day 7 : Variadic functions , closures and pointers

package main

import "fmt"

//! Variadic function
func sum(nums ...int) int {
	total := 0

	for _, num := range nums {
		total = total + num
	}
	return total
}

//! Closures : counter is a function , it's return a function of interger.
func counter() func() int {
	var count int = 0
	return func() int {
		count += 1
		return count
	}
}

//! Pointer in go example
func pointerExample() {
	var intVal = 10
	var intPtr *int = &intVal

	fmt.Println(intPtr) // memory address
	// Use the pointer to print the value it points to
	fmt.Println(*intPtr) // Output: 10
}

func main() {

	// fmt.Println(1, 2, 3, 4, 5, 6, "hello world")
	nums := []int{1, 2, 3, 4, 5, 6}
	// fmt.Println(sum(1, 2, 3, 4, 5, 6))
	fmt.Println(sum(nums...))

	result := counter()
	fmt.Println(result())
	fmt.Println(result())

	pointerExample()

}
