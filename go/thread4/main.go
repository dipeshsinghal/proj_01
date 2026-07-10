package main

import (
	"fmt"
	"sync"
	"time"
)

const Limit = 1000

func worker(number int, receive <-chan int, send chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	defer close(send)
	// Receive data from the channel
	for {
		select {
		case receivedNumber, ok := <-receive:
			if !ok {
				return
			}
			fmt.Printf("[Thread %d] received from other thread: %d\n", number, receivedNumber)
			if receivedNumber >= Limit {
				fmt.Printf("[Thread %d] reached %d > %d (limit), exiting\n", number, receivedNumber, Limit)
				return
			}
			// Send the data back into the channel
			send <- receivedNumber * 2
		case <-time.After(5 * time.Second):
			fmt.Printf("[Thread %d] timeout\n", number)
			return
		}
	}
}

func main() {
	var wg sync.WaitGroup
	// Create an integer channel
	var ch []chan int
	for i := 0; i < 2; i++ {
		ch = append(ch, make(chan int, 1))
	}

	// Start the thread
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go worker(i, ch[i], ch[(i+1)%2], &wg)
	}

	ch[0] <- 1 // Send initial data to the first thread

	// Wait for the threads to finish

	wg.Wait()
}
