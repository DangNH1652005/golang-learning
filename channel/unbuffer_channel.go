package main

import (
	"fmt"
	"time"
)

func register(done chan bool) {
	fmt.Println("Saving user to database...")
	time.Sleep(2 * time.Second)

	fmt.Println("User saved!")
	done <- true
}

func sendEmail(done chan bool) {
	<-done
	fmt.Println("Sending welcome email...")
}

func runRegister() {
	done := make(chan bool)
	go register(done)
	sendEmail(done)
	time.Sleep(5 * time.Second)
}
