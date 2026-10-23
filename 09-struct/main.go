package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type User struct {
	Id    int    `json:"id" desc:"Your id"`
	Name  string `json:"name" desc:"Your name"`
	Age   int    `json:"age"`
	Email string `json:"email"`
}

// value receiver
func (u User) PrintInfo() {
	fmt.Println("ID:", u.Id)
	fmt.Println("Name:", u.Name)
	fmt.Println("Age:", u.Age)
	fmt.Println("Email:", u.Email)
}

func (u User) IsAdult() bool {
	return u.Age >= 18
}

// pointer receiver
func (u *User) UpdateEmail(newEmail string) {
	u.Email = newEmail
}

func (u *User) ChangeAge(newAge int) {
	u.Age = newAge
}

func (u *User) ConvertToJson() string {
	data, err := json.MarshalIndent(u, "", "  ")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	return string(data)
}

func main() {
	u := User{
		Id:    1,
		Name:  "An",
		Age:   17,
		Email: "old@mail.com",
	}

	u.PrintInfo()

	if u.IsAdult() {
		fmt.Println("Adult")
	} else {
		fmt.Println("Not adult")
	}

	u.UpdateEmail("new@mail.com")

	u.ChangeAge(20)

	fmt.Println("After update:")
	u.PrintInfo()

	// pretty JSON
	fmt.Println("Pretty JSON:")
	fmt.Println(u.ConvertToJson())
}
