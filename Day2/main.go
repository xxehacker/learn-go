//! 2025-09-15,	Monday,	Go: Syntax, Variables, Types	Learn variables, constants, built-in types (int, float, bool, string). Practice basic input/output.

package main

import "fmt"

func main() {
	//! string
	var a string = "hello"
	var b string = "world"
	var c string = a + " " + b
	fmt.Println(c)

	//! int
	var d int = 100
	var e int = 200
	var f int = d + e
	fmt.Println(f)

	//! float : float32 , float64
	var g float32 = 100.4
	var h float32 = 200.6
	var i float32 = g + h
	fmt.Println(i)

	//! bool
	var j bool = true
	var k bool = false
	var l bool = j && k
	fmt.Println(l)

	//! short hand
	m := 100
	n := 200
	o := m + n
	fmt.Println(o)

	//! type conversion
	var p int = 100
	var q float32 = 200.5
	// var r float32 = P + q //! error : cannot use p (type int) as type float32 in expression
	var r float32 = float32(p) + q
	fmt.Println(r)

	//! variables
	var s int
	var t int = 100
	t = t + 100
	var u int = 200
	s = t + u
	fmt.Println("value of s is", s) //! value of s is 400

	//! constants
	const v int = 100
	const w int = 200
	// w = w + 300 //! error : cannot assign to w because it is a constant
	const x int = v + w
	fmt.Println(x)

	//! multiple variables
	var y, z int = 100, 200
	fmt.Println(y, z)

	//! multiple variables with initial values
	var a1, b1, c1 = 100, 200, 300
	fmt.Println(a1, b1, c1)

	//! multiple variables with initial values and types
	var a2, b2, c2 int = 100, 200, 300
	fmt.Println(a2, b2, c2)

	//! multiple variables with initial values and types and short hand
	a3, b3, c3 := 100, 200, 300
	fmt.Println(a3, b3, c3)

	//! multiple variables with initial values and types and short hand and multiple variables
	a4, b4, c4, d4, e4 := 100, 200, 300, 400, 500
	fmt.Println(a4, b4, c4, d4, e4)

	//! user input
	var name string
	fmt.Println("Enter your name:")
	fmt.Scan(&name) //! &name is a pointer
	fmt.Println("Your name is", name)

	//! user input with short hand
	newName := ""
	fmt.Println("Enter your name:")
	fmt.Scan(&newName)
	fmt.Println("Your name is", newName)

	//! user input with short hand and multiple variables
	newName1, age := "", 0
	fmt.Println("Enter your name:")
	fmt.Scan(&newName1)
	fmt.Println("Enter your age:")
	fmt.Scan(&age)
	fmt.Println("Your name is", newName1, "and your age is", age)

	//! user output
	fmt.Println("Your name is", newName1, "and your age is", age)

}
