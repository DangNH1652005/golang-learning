package main

import "fmt"

type Employee struct {
	Name string
	Age  int
	Role string
}

func createEmployee() map[string]Employee {
	return map[string]Employee{
		"EMP001": {
			Name: "John Smith",
			Age:  28,
			Role: "Backend Developer",
		},
		"EMP002": {
			Name: "Emily Johnson",
			Age:  25,
			Role: "Frontend Developer",
		},
		"EMP003": {
			Name: "Michael Brown",
			Age:  35,
			Role: "Project Manager",
		},
		"EMP004": {
			Name: "Sophia Davis",
			Age:  27,
			Role: "UI/UX Designer",
		},
		"EMP005": {
			Name: "Daniel Wilson",
			Age:  31,
			Role: "DevOps Engineer",
		},
	}
}

func printEmployee(e map[string]Employee) {
	for k, v := range e {
		fmt.Printf("Key: %s\n", k)
		fmt.Printf("Name: %s\n", v.Name)
		fmt.Printf("Age: %d\n", v.Age)
		fmt.Printf("Role: %s\n", v.Role)
		fmt.Println()
	}
}
