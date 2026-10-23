package main

import "fmt"

func main() {
	var length, width int

	fmt.Scanf("%v %v", &length, &width)

	area := length * width

	perimeter := (length + width) * 2

	fmt.Println("Area:", area)
	fmt.Println("Perimeter:", perimeter)
}
