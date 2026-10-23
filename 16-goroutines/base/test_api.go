package main

import (
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

func fetch(url string, wg *sync.WaitGroup) {
	defer wg.Done()

	start := time.Now()

	resp, err := http.Get(url)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer resp.Body.Close()

	io.ReadAll(resp.Body)

	fmt.Printf("%s finished in %v\n", url, time.Since(start))
}

func runConcurrentApi() {
	start := time.Now()

	urls := []string{
		"https://jsonplaceholder.typicode.com/posts/1",
		"https://jsonplaceholder.typicode.com/posts/2",
		"https://jsonplaceholder.typicode.com/posts/3",
		"https://jsonplaceholder.typicode.com/posts/4",
	}

	var wg sync.WaitGroup

	for _, url := range urls {
		wg.Add(1)
		go fetch(url, &wg)
	}

	wg.Wait()

	fmt.Println("Total time:", time.Since(start))
}

func runSequentialApi() {
	start := time.Now()

	urls := []string{
		"https://jsonplaceholder.typicode.com/posts/1",
		"https://jsonplaceholder.typicode.com/posts/2",
		"https://jsonplaceholder.typicode.com/posts/3",
		"https://jsonplaceholder.typicode.com/posts/4",
	}

	var wg sync.WaitGroup

	for _, url := range urls {
		wg.Add(1)
		fetch(url, &wg) // Không dùng goroutine
	}

	fmt.Println("Total time:", time.Since(start))
}
