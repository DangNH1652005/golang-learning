package main

import "fmt"

var myInt int = 10

func main() {
	fmt.Println(myInt)

	age := 25
	year := 2023
	fmt.Println(age, year)

	year, name := 2024, "Code and learn"
	name = "code and learn"
	fmt.Println(year, name)
}
