package main

import "fmt"

func isEven(nums int) bool {
	return nums%2 == 0
}

func isOdd(nums int) bool {
	return nums%2 != 0
}

func filter(numbers []int, predicate func(int) bool) []int {
	slice_numbser := []int{}
	for _, v := range numbers {
		if predicate(v) {
			slice_numbser = append(slice_numbser, v)
		}
	}
	return slice_numbser
}

func main() {
	numbers := []int{1, 2, 3, 4, 5, 6}

	fmt.Println(filter(numbers, isEven))
	fmt.Println(filter(numbers, isOdd))

}
