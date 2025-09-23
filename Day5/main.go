//* Day 5 (2025-09-18 - Thursday): Go: Arrays, Slices

package main

import (
	"fmt"
	"slices"
)

func ExampleSlices() {
	fmt.Println("In Go, slices are dynamic, flexible views into arrays that can grow or shrink in size.They are used more often than arrays because they support easy appending, slicing, and iteration")
	//* Uninitialized slice is nil
	var nums []int
	fmt.Println(nums)
	//! Check nums is nil (null) or not
	if nums == nil {
		fmt.Println("Yes", len(nums))
	} else {
		fmt.Println("No", len(nums))
	}

	//! Creating a Slice
	nums2 := []int{1, 2, 3, 4} //* Slice of ints
	fmt.Println(nums2)         //* [1 2 3 4]

	//! Using make to Create a Slice
	numss := make([]int, 3) //* Slice with length 3, initialized with zeros
	fmt.Println(numss)      //* [0 0 0]
	numss[0] = 7
	numss[1] = 8
	numss[2] = 9
	fmt.Println(numss) //* [7 8 9]

	//! Appending to a Slice
	nums3 := []int{1, 2, 3}
	nums3 = append(nums3, 4, 5) //* Add more elements
	fmt.Println(nums3)          //* [1 2 3 4 5]

	//! Slicing an Existing Slice
	nums4 := []int{10, 20, 30, 40, 50}
	part := nums4[1:4] //* Take elements at index 1,2,3
	fmt.Println(part)  //* [20 30 40]

	//! 2D Slice Example (Dynamic 2D Array)
	matrix := [][]int{
		{1, 2},
		{3, 4},
	}
	fmt.Println(matrix) //* [[1 2] [3 4]]

	matrix = append(matrix, []int{5, 6}) //* Add new row dynamically
	fmt.Println(matrix)                  //* [[1 2] [3 4] [5 6]]

	//! Using make to Create a Slice with capacity
	numbers := make([]int, 3, 5) // length=3, capacity=5
	fmt.Println(numbers)         // [0 0 0] (default values)

	fmt.Println("Length:", len(numbers))   // 3
	fmt.Println("Capacity:", cap(numbers)) // 5

	//* Append new elements (still within capacity)
	numbers = append(numbers, 10, 20)
	fmt.Println(numbers)                   // [0 0 0 10 20]
	fmt.Println("Length:", len(numbers))   // 5
	fmt.Println("Capacity:", cap(numbers)) // 5

	//* Append beyond capacity (new underlying array allocated)
	numbers = append(numbers, 30)
	fmt.Println(numbers)                   // [0 0 0 10 20 30]
	fmt.Println("Length:", len(numbers))   // 6
	fmt.Println("Capacity:", cap(numbers)) //* capacity grows (usually doubles) : 10

	//! Copy function
	var num1 = make([]int, 5, 10)
	num1 = append(num1, 2)
	var num2 = make([]int, len(num1))
	fmt.Println(num1, num2)
	//* Copy elements from num1 to num2 copy(destination,source)
	copy(num2, num1)
	fmt.Println("num1: ", num1)
	fmt.Println("num2 after copy from num1: ", num2)

	//! slice operator
	var nums_ = []int{199, 277, 3340, 420, 3450}
	fmt.Println(nums_[0:4]) //note: [from:to]
	fmt.Println(nums_[:4])
	fmt.Println(nums_[1:])
	fmt.Println(nums_[1:])

	//! slices package
	num_list1 := []int{10, 203, 406, 506, 50}
	num_list2 := []int{120, 2303, 440, 550, 550}

	fmt.Println("Original list1:", num_list1)
	fmt.Println("Original list2:", num_list2)

	//* Reverse num_list2
	slices.Reverse(num_list2)

	fmt.Println("Reversed list2:", num_list2)
}

func main() {
	//! Arrays
	var nums [5]int
	//* check length of a array using len
	fmt.Println("length of the nums array: ", len(nums))

	nums[0] = 1
	fmt.Println(nums[0])
	fmt.Println(nums)

	//! Two main ways to declare a fixed-size string array:
	//* 1. Using var
	var strArr [5]string //* Declare an array of 5 strings
	strArr[0] = "hello"
	fmt.Println(strArr)

	//* 2. Using := with a Composite Literal
	strArr1 := [5]string{} //* Declare and initialize an empty array of 5 strings
	strArr1[0] = "hello world1"
	strArr1[1] = "hello world2"
	strArr1[2] = "hello world3"
	strArr1[3] = "hello world4"
	//note: strArr1[5] = "hello world25" //! Error : index 5 out of bounds
	fmt.Println(strArr1)

	//* 3. Initialize with Values Directly
	strArr3 := [5]string{"hello", "world"} //* "hello" at index 0, "world" at index 1
	fmt.Println(strArr3)
	//* insert a string in 2 index
	strArr3[2] = "mridu"
	fmt.Println(strArr3)
	//* access 1 index
	fmt.Println(strArr3[1])

	//! Boolean array
	bolArr := [5]bool{} //! empty boolean array with short variable declaration
	fmt.Println(bolArr)
	//* insert a bool value in 1 index
	bolArr[1] = true
	fmt.Println(bolArr)
	//* access 1 index
	fmt.Println(bolArr[1])

	fmt.Print("-------------------------\n")

	//! To declare it in a single line
	numsValues := [3]int{1, 2, 3}
	fmt.Println(numsValues)

	//! 2D array
	nms := [2][2]int{{13, 5}, {2, 4}}
	fmt.Println(nms)
	//* Access elements using row and column indices
	fmt.Println(nms[0][0]) //* 13 (row 0, column 0)
	fmt.Println(nms[1][1]) //* 4  (row 1, column 1)
	//* Inserting Elements
	nms[0][1] = 99   //* change value at row 0, col 1
	nms[1][0] = 42   //* change value at row 1, col 0
	fmt.Println(nms) //* [[13 99] [42 4]]

	//Note: Looping Over a 2D Array
	for i := 0; i < len(nms); i++ {
		for j := 0; j < len(nms[i]); j++ {
			fmt.Printf("nms[%d][%d] = %d\n", i, j, nms[i][j])
		}
	}
	ExampleSlices()

}
