package main

import (
	"fmt"
	"reflect"
)

func base() {
	s := []int{1, 2, 3, 4, 5}
	a := [5]int{1, 2, 3, 4, 5}
	fmt.Println(reflect.TypeOf(s).Kind() == reflect.Slice)
	fmt.Println(reflect.TypeOf(a).Kind() == reflect.Array)

	num := a[1:4] // this is slice not array
	fmt.Println(num)

	// make
	make_slice := make([]int, 3, 5)
	fmt.Println("Length: ", len(make_slice))
	fmt.Println("Capacity: ", cap(make_slice))

	make_slice = append(make_slice, 1, 2, 3, 4, 5, 6, 7, 8)
	fmt.Println("Length: ", len(make_slice))
	fmt.Println("Capacity: ", cap(make_slice))
}

func iterate() {
	fruits := []string{"banana", "apple", "mango", "cherry", "lemon"}

	// for i := 0; i < len(fruits); i++ {
	// fmt.Println(fruits[i])
	// }

	for key, value := range fruits {
		fmt.Printf("fruit[%d] = %s \n", key, value)
	}
}

// add element into slice
func add() {
	slice1 := []int{1, 2, 3}
	slice1 = append(slice1, 4, 5)
	fmt.Println(slice1)

	slice2 := []int{6, 7, 8}
	slice1 = append(slice1, slice2...)
	fmt.Println(slice1)
}
