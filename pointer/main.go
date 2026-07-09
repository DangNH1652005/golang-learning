package main

import (
	"fmt"
)

func base() {
	name := "Harry Potter"
	fmt.Println("=== Information name variable ===")
	fmt.Printf("Data type: %T \n", name)
	fmt.Printf("Address: %v \n", &name)
	fmt.Println()

	ptrName := &name
	fmt.Println("=== Information ptrName variable ===")
	fmt.Printf("Data type: %T \n", ptrName)
	fmt.Printf("Address: %v \n", &ptrName)
	fmt.Printf("Find value name from ptrName: %v \n", *ptrName)
	fmt.Println()

	ptrName2 := &ptrName
	fmt.Println("=== Information ptrName2 variable ===")
	fmt.Printf("Data type: %T \n", ptrName2)
	fmt.Printf("Address: %v \n", &ptrName2)
	fmt.Printf("Find value ptrName from ptrName: %v \n", *ptrName2)
	fmt.Printf("Find value name from ptrName: %v \n", **ptrName2)
}

func showUsers(users []string) {
	fmt.Println("==== Show users ====")
	for index, value := range users {
		fmt.Printf("%d. %s \n", index, value)
	}
}

func updateUser(username *string) {
	*username = "UpdateUser"
}

func main() {
	// khi nao dung pointer
	users := []string{
		"Harry",
		"John",
		"Alice",
		"David",
		"Emma",
		"Lucas",
		"Sophia",
		"James",
	}
	updateUser(&users[0])
	showUsers(users)
}
