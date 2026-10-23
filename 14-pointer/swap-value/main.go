package main

import "fmt"

func swap(a, b *int) {
	tmp := *a
	fmt.Println(tmp)
	*a = *b
	fmt.Println(&a)
	*b = tmp
}

func main() {
	var a, b int

	fmt.Scan(&a, &b)
	fmt.Println("Before:", a, b)

	swap(&a, &b)

	fmt.Println("After:", a, b)

}
