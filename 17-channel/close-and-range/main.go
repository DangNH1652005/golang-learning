package main

import (
	"fmt"
	"time"
)

func processLogs(ch chan string) {
	for {
		log, ok := <-ch
		if ok == false {
			fmt.Println("Channel close")
			break
		} else {
			fmt.Printf("Processing: %s\n", log)
			time.Sleep(1 * time.Second)
			fmt.Printf("Done: %s\n", log)
		}

	}
}

func main() {
	ch := make(chan string, 2)
	go processLogs(ch)

	logs := []string{
		"[INFO] Server started",
		"[WARN] High memory usage",
		"[ERROR] Database connection failed",
		"[INFO] Server recovered",
	}

	for _, log := range logs {
		ch <- log
		fmt.Printf("Queued: %s\n", log)
	}

	close(ch)

	time.Sleep(time.Second * 5)
}
