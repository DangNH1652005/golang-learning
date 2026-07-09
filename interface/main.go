package main

import (
	"fmt"

	"interface/dog"
	"interface/mouse"
	"interface/service"
)

func MakeSound(a service.Animal) {
	fmt.Printf("Tieng keu cua %s\n", a.GetName())
	fmt.Printf(a.Speak())
}

func MakeSoundPlus(p service.AnimalPlus) {
	fmt.Printf("Tieng keu cua %s\n", p.GetName())
	fmt.Printf(p.Speak())
	fmt.Println(p.Eat())
}

// empty interface
func PrintValie(val interface{}) {
	// type assertion
	str, ok := val.(string)
	if ok {
		fmt.Println(str)
	} else {
		fmt.Println("Please send a string")
	}

	// type switch
	switch val.(type) {
	case int:
		fmt.Println(val)
	case float64:
		fmt.Println(val)
	default:
		fmt.Println("Type invalid")
	}
}

func main() {
	PrintValie("==============================")
	myDog, err := dog.New("Bully")
	if err != nil {
		panic(err) // print error and stop program
	}
	MakeSound(myDog)

	myMount, err := mouse.New("Mickey")
	if err != nil {
		panic(err) // print error and stop program
	}
	fmt.Println(myMount.Run())
}
