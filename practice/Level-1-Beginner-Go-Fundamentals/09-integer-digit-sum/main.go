package main

import "fmt"

func sum(num int) int {
	if num <= 0 {
		return 0
	} else {
		return sum(num/10) + num%10
	}
}

func main() {
	var num int
	fmt.Scanf("%v", &num)
	fmt.Println(sum(num))
}
