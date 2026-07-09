package main

import (
	"cmp"
	"fmt"

	"golang.org/x/exp/constraints"
)

// generic with struct
type Box[T any] struct {
	Content T
}

// generic
func PrintValue[T any](value T) {
	fmt.Println(value)
}

// comparable (chi su dung voi == va !=)
func IsEqual[T comparable](a, b T) bool {
	return a == b
}

// cmpOrdered (su dung khi so sanh)
func Max[T cmp.Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

// constraints
type Number interface {
	constraints.Integer | constraints.Float
}

func Add[T Number](a, b T) T {
	return a + b
}

func main() {
	stringBox := Box[string]{
		Content: "Golang with me",
	}

	intBox := Box[int]{
		Content: 99,
	}

	PrintValue(stringBox.Content)
	PrintValue(intBox.Content)
	fmt.Println(Add(3.12, 6))
}
