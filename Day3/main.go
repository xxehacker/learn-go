// **Day 3 (2025-09-16 - Tuesday): Go: Control Flow** _Understand if/else, switch, and for loops. Write small programs demonstrating each

package main

import "fmt"

func main() {

	//! if/else
	num1 := 100
	num2 := 100

	if num1 > num2 {
		fmt.Println("num1 is greater than num2: ", num1)
	} else {
		fmt.Println("num2 is greater than num1: ", num2)
	}

	//! if/else if : example 1
	if num1 > num2 {
		fmt.Println("num1 is greater than num2", num1)
	} else if num2 > num1 {
		fmt.Println("num2 is greater than num1", num2)
	} else {
		fmt.Println("num1 and num2 are equal")
	}

	//! example 2
	time := 22
	if time < 10 {
		fmt.Println("Good morning.")
	} else if time < 20 {
		fmt.Println("Good day.")
	} else {
		fmt.Println("Good evening.")
	}

	//! Nested if/else
	num := 20
	if num >= 10 {
		fmt.Println("Num is more than 10.")
		if num > 15 {
			fmt.Println("Num is also more than 15.")
		}
	} else {
		fmt.Println("Num is less than 10.")
	}

	//! if/else with short hand
	if num := 20; num >= 10 {
		fmt.Println("Num is more than 10.")
		if num > 15 {
			fmt.Println("Num is also more than 15.")
		}
	} else {
		fmt.Println("Num is less than 10.")
	}

	//! switch (string example 1)
	name := "Mridupawan"

	switch name {
	case "Mridupawan":
		fmt.Println("Hello, Mridupawan!")
	case "Mridupawan Bordoloi":
		fmt.Println("Hello, Mridupawan Bordoloi!")
	default:
		fmt.Println("Hello, unknown person!")
	}

	//! switch (int example 2)
	day := 4

	switch day {
	case 1:
		fmt.Println("Monday")
	case 2:
		fmt.Println("Tuesday")
	case 3:
		fmt.Println("Wednesday")
	case 4:
		fmt.Println("Thursday")
	case 5:
		fmt.Println("Friday")
	case 6:
		fmt.Println("Saturday")
	case 7:
		fmt.Println("Sunday")
	}

	//! switch (int example 3)
	switch num1 {
	case 1:
		fmt.Println("num1 is 1")
	case 2:
		fmt.Println("num1 is 2")
	default:
		fmt.Println("num1 is not 1 or 2")
	}

	//! multi case
	day_of_week := 5

	switch day_of_week {
	case 1, 3, 5:
		fmt.Println("Odd weekday")
	case 2, 4:
		fmt.Println("Even weekday")
	case 6, 7:
		fmt.Println("Weekend")
	default:
		fmt.Println("Invalid day of day number")
	}

	//! for loop example
	var number = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	// for i := 0; i < len(number); i++ {
	// 	fmt.Println(number[i])
	// }

	var i int

	for i = 0; i < len(number); i++ {
		fmt.Println(number[i])
	}

	//! infinite loop
	// for {
	// 	fmt.Println("Hello, World!")
	// }

	//! for loop with break and continue examples
	for i := 0; i < 10; i++ {
		if i == 5 {
			break
		}
		fmt.Println(i)
	}

	for i := 0; i < 10; i++ {
		if i == 5 {
			continue
		}
		fmt.Println(i)
	}

	for i := 0; i < 10; i++ {
		if i%2 == 0 {
			continue
		}
		fmt.Println(i)
	}

	//! nested for loop
	adj := [2]string{"big", "tasty"}
	fruits := [3]string{"apple", "orange", "banana"}
	for i := 0; i < len(adj); i++ {
		for j := 0; j < len(fruits); j++ {
			fmt.Println(adj[i], fruits[j])
		}
	}

	//! range
	fruits1 := [3]string{"apple", "orange", "banana"}
	for index, val := range fruits1 {
		fmt.Printf("%v\t%v\n", index, val)
	}

	fruits2 := [3]string{"apple", "orange", "banana"}
	for _, val := range fruits2 {
		fmt.Printf("%v\n", val)
	}

	fruits3 := [3]string{"apple", "orange", "banana"}
	for idx, _ := range fruits3 {
		fmt.Printf("%v\n", idx)
	}

	//! if/else: error
	// temperature := 14
	// if (temperature > 15) {
	// 	fmt.Println("It is warm out there.")
	// } // this raises an error
	// else {
	// 	fmt.Println("It is cold out there.")
	// }

	//! switch: error
	// a := 3

	// switch a {
	// case 1:
	// 	fmt.Println("a is one")
	// case "b":
	// 	fmt.Println("a is b")
	// }

}
