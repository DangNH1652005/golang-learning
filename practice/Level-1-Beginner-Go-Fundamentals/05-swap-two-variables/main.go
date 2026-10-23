package main

import "fmt"

func main() {
	var i, j int
	fmt.Scanf("%v %v", &i, &j)
	j, i = i, j

	fmt.Println(i, j)

}
