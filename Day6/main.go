// Day 6  Maps, Structs & Methods**   _Maps , Create custom data types with structs. Attach methods using value/pointer receivers.

package main

import (
	"fmt"
	"maps"
)

func main() {
	//! create a map in Go (key , value pair)
	mapExample := make(map[string]int)
	mapExample["age"] = 24
	mapExample["year"] = 2025

	//! Accessing Values via key
	fmt.Println(mapExample["age"])
	fmt.Println(mapExample["year"])

	//Note: In Go 1.13 and later versions, i can initialize a map when declaring it
	m := map[string]int{
		"apple":  1,
		"banana": 2,
	}
	fmt.Println(m) //* output: map[apple:1 banana:2]
	fmt.Println(len(m))

	//! Adding Elements
	m["orange"] = 3
	m["strawberry"] = 4
	m["grapes"] = 5
	fmt.Println(m)

	//! Updating Elements
	m["apple"] = 10
	fmt.Println(m)
	m["banana"] = 4
	fmt.Println(m)

	//! Accessing Values
	value := m["apple"]
	fmt.Println("value of apple: ", value)

	value2 := m["cake"]
	fmt.Println(value2) //Note: ! if the key does not exists then it will return zero values - int returns 0 , string returns empty string and bool returns false

	//! Checking if a Key Exists
	if value, ok := m["banana"]; ok {
		fmt.Println("Banana is in the map.", value)
	}

	//! Deleting Entries
	delete(m, "apple")
	fmt.Println(m) //* map[banana:4 grapes:5 orange:3 strawberry:4]

	//! clear
	clear(m)
	fmt.Println(m) //* map[]

	//! Compared map using maps package
	m1 := map[string]int{
		"apple": 100,
	}
	m2 := map[string]int{
		"apple": 100,
	}
	fmt.Println(maps.Equal(m1, m2))

}
