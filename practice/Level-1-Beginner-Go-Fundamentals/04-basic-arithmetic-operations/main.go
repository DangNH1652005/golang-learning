package main

import "fmt"

func main() {
	var i, j int
	fmt.Scanf("%v %v", &i, &j)
	sum := i + j
	difference := i - j
	product := i * j
	quotient := i / j
	remainder := i % j

	fmt.Println(sum)
	fmt.Println(difference)
	fmt.Println(product)
	fmt.Println(quotient)
	fmt.Println(remainder)
}
