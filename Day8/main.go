//! Day 8: Struct

package main

import (
	"fmt"
	"time"
)

type order struct {
	id        string
	price     float32
	status    string
	createdAt time.Time
}

func newOrder(id string, price float32, status string) *order {
	//! initial setup
	myOrder3 := order{
		id:     id,
		price:  price,
		status: status,
	}

	return &myOrder3
}

// ! receiver type
func (o *order) changeStatus(status string) {
	o.status = status
}

func (o order) getPrice() float32 {
	return o.price
}

func main() {
	//! if i dont set any field , default value is zero value
	MyOrder := order{
		id:     "1",
		price:  1000,
		status: "pending",
	}

	MyOrder.createdAt = time.Now()

	fmt.Println("Order stuct demo: ", MyOrder)

	//! Access a element
	fmt.Println("price:", MyOrder.price)
	//! update a element
	MyOrder.status = "paid"

	fmt.Println("Order stuct demo: ", MyOrder)

	MyOrder2 := order{
		id:        "2",
		price:     20000.2,
		status:    "successful",
		createdAt: time.Now(),
	}
	fmt.Println("Order stuct demo 2 :", MyOrder2)
	MyOrder2.changeStatus("confirmed")
	fmt.Println("Order stuct demo 2 :", MyOrder2)
	fmt.Println(MyOrder2.getPrice())

	//! constructor simulate
	myOrder3 := newOrder("3", 40000, "pending")
	fmt.Println("myOrder3: ", myOrder3)

	//! new syntaks
	language := struct {
		name   string
		isGood bool
	}{
		"Golang", true,
	}

	fmt.Println("lang: ", language)

}
