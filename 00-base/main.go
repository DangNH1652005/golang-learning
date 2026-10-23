package main

import (
	"fmt"
)

func base() {
	const vipBonus = 500
	username := "Dang"
	password := "123456"

	inputUsername := "Dang"
	inputPassword := "123456"

	balace := 2000
	isVIP := true

	fmt.Println("1. Dang nhap")
	checkLogin := username == inputUsername && password == inputPassword
	if checkLogin {
		fmt.Println("Dang nhap thanh cong")
	} else {
		fmt.Println("Dang nhap that bai")
	}

	fmt.Println("2. Kiem tra VIP")
	if isVIP {
		balace += vipBonus
		fmt.Println("Ban la thanh vien VIP")
	} else {
		fmt.Println("Ban khong phai VIP")
	}

	fmt.Println("3. Mo phong mua vat pham")
	itemName := "Sword"
	itemPrice := 300

	for i := 0; i >= 0; i++ {
		if balace < itemPrice {
			fmt.Println("Khong du tien de mua ", itemName)
			break
		}
		balace -= itemPrice
		fmt.Println("Da mua ", itemName)
		fmt.Println("Gia: ", itemPrice)
		fmt.Println("So du: ", balace)
	}

	fmt.Println("Game over")
}

func main() {
	value := add(1, 2)
	fmt.Println(value)
}
