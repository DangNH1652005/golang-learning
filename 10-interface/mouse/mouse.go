package mouse

import (
	"errors"
	"strings"

	"interface/service"
)

type Mouse struct {
	Name string `json:"name"`
}

func New(name string) (service.AnimalAction, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("name cannot be empty")
	}

	if len(name) > 58 {
		return nil, errors.New("name is too long")
	}

	return &Mouse{
		Name: name,
	}, nil
}

func (c *Mouse) GetName() string {
	return c.Name
}

func (c Mouse) Speak() string {
	return "CHIT CHIT\n"
}

func (c *Mouse) Run() string {
	return "Chay rat nhanh"
}
