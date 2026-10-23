package main

import (
	"fmt"
	"time"
)

type Order struct {
	ID      int
	Product string
}

func processOrder(ch chan Order) {
	for order := range ch {
		fmt.Printf("Processing order: %d - %s\n", order.ID, order.Product)
		time.Sleep(2 * time.Second)
		fmt.Printf("Finished order: %d - %s\n", order.ID, order.Product)
	}
}

func main() {
	ch := make(chan Order)

	go processOrder(ch)

	orders := []Order{
		{ID: 1, Product: "Keyboard"},
		{ID: 2, Product: "Mouse"},
		{ID: 3, Product: "Monitor"},
	}

	for _, order := range orders {
		ch <- order
		fmt.Println("Received order:", order.ID, "-", order.Product)
	}

	close(ch)

	time.Sleep(7 * time.Second)
	fmt.Println("All order processed")
}
