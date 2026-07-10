package main

// no channel syncronize the threads, so the threads will run independently and will not wait for each other to finish before proceeding. This

import (
	"fmt"
	"sync"
	"time"
)

type SafeCounter struct {
	mu    sync.Mutex
	value int
}

var counter SafeCounter

const Limit = 50

func worker(number int, c *SafeCounter, wg *sync.WaitGroup) {
	defer wg.Done()
	exit := false
	for !exit {
		c.mu.Lock()
		if c.value%(2-number) == 0 {
			c.value++
			fmt.Printf("[Thread %d] c.value=%d\n", number, c.value)
			if c.value >= Limit {
				exit = true
			}
		} else {
			// when it is nto the turn of the thread, it will not print the value of c.value and will wait for 1 second before checking again
			fmt.Printf("[Thread %d] not printing c.value=%d\n", number, c.value)
		}
		c.mu.Unlock()
		time.Sleep(1 * time.Second)
	}
}

func main() {
	var wg sync.WaitGroup
	// Start the thread
	counter.value = 1

	for i := 0; i < 2; i++ {
		wg.Add(1)
		go worker(i, &counter, &wg)
	}
	// Wait for the threads to finish

	wg.Wait()
}
