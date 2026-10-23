package main

import "fmt"

func main() {
	var name string
	var age int
	var country string

	fmt.Scan(&name)
	fmt.Scan(&age)
	fmt.Scan(&country)

	fmt.Println("Name:", name)
	fmt.Println("Age:", age)
	fmt.Println("country:", country)
}
