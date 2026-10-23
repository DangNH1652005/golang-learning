package main

import "fmt"

func main() {
	// Array declaration basic form
	var a [5]int
	fmt.Println(a)

	// Array declaration with element
	b := [5]int{1, 2, 3, 4, 5}
	fmt.Println(b)

	// Sparse array declaration
	c := [5]int{5, 2: 10, 50}
	fmt.Println(c)

	// Implicit length declaration
	d := [...]int{3, 4, 1, 2}
	fmt.Println(d)

	value := d[0]
	fmt.Println(value)
}
