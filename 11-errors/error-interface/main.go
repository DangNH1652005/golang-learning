package main

import (
	"errors"
	"fmt"
)

type User struct {
	ID    int
	Name  string
	Email string
}

var users = []User{
	{ID: 1, Name: "John", Email: "john@example.com"},
	{ID: 2, Name: "Alice", Email: "alice@example.com"},
}

func getUserByID(id int) (User, error) {
	for _, user := range users {
		if user.ID == id {
			return user, nil
		}
	}
	return User{}, errors.New("user not found")
}

func main() {
	user, err := getUserByID(1)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("User:", user.Name)
	fmt.Println("Email:", user.Email)
}
