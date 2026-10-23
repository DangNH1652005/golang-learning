package dog

import (
	"errors"
	"strings"
)

type Dog struct {
	Name string `json:"name"`
}

// constructor
func New(name string) (*Dog, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("name cannot be empty")
	}

	if len(name) > 58 {
		return nil, errors.New("name is too long")
	}

	return &Dog{
		Name: name,
	}, nil
}

func (d *Dog) GetName() string {
	return d.Name
}

func (d Dog) Speak() string {
	return "GAU GAU\n"
}
