package main

import (
	"fmt"
	"strings"
)

type AppError struct {
	Code    int
	Message string
}

func (e AppError) Error() string {
	return e.Message
}

type User struct {
	ID       int
	Username string
	Email    string
}

var users = []User{
	{ID: 1, Username: "john", Email: "john@example.com"},
}

func registerUser(username string, email string) (User, error) {
	username = strings.TrimSpace(username)

	if username == "" {
		return User{}, AppError{
			Code:    409,
			Message: "username cannot be empty",
		}
	}

	for _, user := range users {
		if user.Email == email {
			return User{}, AppError{
				Code:    400,
				Message: "email already exists",
			}
		}
	}

	newUser := User{
		ID:       len(users) + 1,
		Username: username,
		Email:    email,
	}

	users = append(users, newUser)

	return newUser, nil
}

func main() {
	user, err := registerUser("alice", "john1@example.com")

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Registered:", user.Username)
}
