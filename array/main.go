package main

import "fmt"

type Employer struct {
	Id   int
	Name string
	Age  int
}

func main() {
	employers := [...]Employer{
		{Id: 1, Name: "Harry", Age: 18},
		{Id: 2, Name: "Jame", Age: 20},
		{Id: 3, Name: "Moon", Age: 10},
	}

	for _, value := range employers {
		fmt.Println(value)
	}
}
