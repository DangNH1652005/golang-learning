package main

import "fmt"

func declaration() {
	drink := map[string]int{
		"coffee": 500,
		"tea":    300,
	}
	fmt.Printf("%+v\n", drink)

	// use make to declare
	fruit := make(map[string]int)
	fruit["apple"] = 10
	fruit["banana"] = 20
	fruit["orange"] = 30
	fruit["lemon"] = 40
	fruit["waterlemon"] = 50

	printElement(fruit)
}

// check element is exist in map
func isExistElement(m map[string]int, key string) bool {
	value, exists := m[key]
	if exists {
		fmt.Println("value:", value)
		return true
	}
	fmt.Println("Ket not exist")
	return false
}

func printElement(m map[string]int) {
	for k, v := range m {
		fmt.Printf("%s:%d\n", k, v)
	}
}

func main() {
	employees := createEmployee()
	printEmployee(employees)
}
