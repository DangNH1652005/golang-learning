package main

import (
	"fmt"
	"math"
)

func main() {
	const pi = math.Pi

	var x int
	fmt.Scanf("%v", &x)

	area := pi * (math.Pow(float64(x), 2))
	fmt.Println(area)

}
