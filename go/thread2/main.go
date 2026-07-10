package main

import (
	"fmt"
	"sync"
	"time"
)

func worker(id int, wg *sync.WaitGroup) {
	// 3. Decrement the counter when the goroutine completes
	defer wg.Done()

	fmt.Printf("Worker %d starting\n", id)
	time.Sleep(time.Second * 5)
	fmt.Printf("Worker %d done\n", id)
}

func main() {
	var wg sync.WaitGroup

	for i := 1; i <= 3; i++ {
		// 1. Increment the WaitGroup counter
		wg.Add(1)

		// 2. Pass the WaitGroup pointer to the thread
		go worker(i, &wg)
	}

	// 4. Block execution here until the counter hits 0
	wg.Wait()
	fmt.Println("All threads finished.")
}
