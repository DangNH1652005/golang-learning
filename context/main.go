package main

import (
	"context"
	"fmt"
	"time"
)

func employee(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			fmt.Println("Work was cancel: ", ctx.Err())
			return
		default:
			priority := ctx.Value("priority")
			fmt.Println("Woking ... priority: ", priority)
			time.Sleep(500 * time.Millisecond)
		}
	}
}

func runContext() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	ctx = context.WithValue(ctx, "priority", "high")
	go employee(ctx)

	time.Sleep(3 * time.Second)
}

func main() {
	raceCondition()
}
