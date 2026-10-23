package main

import "fmt"

func main() {
	var myString string
	//Zero value for string is ""

	myString = "Hello world"
	fmt.Println(myString)

	var firstName, lastName string
	firstName = "code"
	lastName = "learn"

	var fullName string
	// fullName = firstName + " " + lastName
	// fmt.Println(fullName)

	// fmt.Printf("%s %s", firstName, lastName)

	fullName = fmt.Sprintf("%s %s", firstName, lastName)
	fmt.Println(fullName)
}
