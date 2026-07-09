package main

import "fmt"

func createSubSlice() {
	slice := []int{10, 20, 30, 40, 50}
	subSlice := slice[1:4]

	fmt.Println(subSlice)
}

// Difference between cap and len in slice
func capAndLen() {
	slice := []int{10, 20, 30, 40, 50}
	subSlice := slice[2:4]
	subSlice = append(subSlice, 90, 100)
	fmt.Println(subSlice)
	fmt.Println("Length:", len(subSlice))
	fmt.Println("Capacity:", cap(subSlice))
}
