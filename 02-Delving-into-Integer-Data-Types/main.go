package main

import "fmt"

func main() {
	// variable of type uint8
	var smalPositiveValue uint8
	smalPositiveValue = 10
	fmt.Println(smalPositiveValue)

	// variable of type int8
	var smalPositiveNagativeInt int8
	smalPositiveNagativeInt = -10
	fmt.Println(smalPositiveNagativeInt)
	// uint16, uint32, uint64
	// int16, int32, int64

	var myInt int = 230000043
	fmt.Println(myInt)
	// to typecase a value int()

	myInt = int(smalPositiveNagativeInt)
	myInt = int(smalPositiveValue)

	var myByte byte = 'A'
	fmt.Println(myByte)
	// byte is mainly use to represent raw data
	// and also to distinguish between uint8 and byte
	// since byte is an alias for uint8

	// rune is an alias for int32
	var myRune rune = 'B'
	fmt.Println(myRune)

}
