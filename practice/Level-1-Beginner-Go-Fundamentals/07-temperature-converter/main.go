package main

import "fmt"

func main() {
	var x int
	fmt.Scanf("%v", &x)
	result := float64(x)*(9.0/5) + 32

	fmt.Println(result)

}
