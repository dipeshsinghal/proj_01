package main

import (
	"fmt"
	"sync"
)

type Message struct {
	Id      int
	Message int
}

func main() {
	var wg sync.WaitGroup
	numWorkers := 5

	// Create 6 channels for 5 workers (input, middle links, final output)
	channels := make([]chan Message, numWorkers+1)
	for i := 0; i <= numWorkers; i++ {
		// A buffer of 1 prevents workers from locking up while handing off data
		channels[i] = make(chan Message, 1)
	}

	// Start workers in a chain link
	// Worker 0: reads from channels[0], writes to channels[1]
	// Worker 1: reads from channels[1], writes to channels[2]
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go chainWorker(i, channels[i], channels[i+1], &wg)
	}

	// Start a separate goroutine to consume the final output
	// This prevents the last worker from blocking
	go func() {
		for finalMsg := range channels[numWorkers] {
			fmt.Printf("[FINAL OUTPUT] Processed value: %d (Last touched by Worker %d)\n",
				finalMsg.Message, finalMsg.Id)
		}
	}()

	// Main pushes data into the front of the chain (channels[0])
	for i := 1; i <= 3; i++ {
		fmt.Printf("[MAIN] Sending: %d\n", i)
		channels[0] <- Message{Id: -1, Message: i}
	}

	// Close the first channel to start the shutdown chain reaction
	close(channels[0])

	// Wait for all workers to finish their queues and exit
	wg.Wait()
	fmt.Println("[MAIN] All workers finished cleanly.")
}

func chainWorker(id int, input <-chan Message, output chan<- Message, wg *sync.WaitGroup) {
	defer wg.Done()
	// When this worker finishes its input, close its output for the next worker
	defer close(output)

	// Range automatically handles the channel closure cleanly
	for msg := range input {
		fmt.Printf("[Worker %d] Received: %d from ID: %d\n", id, msg.Message, msg.Id)

		// Modify the message and pass it forward
		msg.Message = msg.Message + 10
		msg.Id = id

		output <- msg
	}
}

// package main

// import (
// 	"fmt"
// 	"sync"
// )

// type Message struct {
// 	Id      int
// 	Message int
// }

// func main() {
// 	fmt.Println("Hello, world!")
// 	var wg sync.WaitGroup
// 	inputs := make([]chan Message, 100)
// 	defer close(inputs[0])
// 	for i := 0; i < 5; i++ {
// 		inputs[i] = make(chan Message)
// 	}

// 	for i := 0; i < 5; i++ {
// 		wg.Add(1)
// 		go worker(i, inputs[i], inputs[i+1], &wg)
// 	}

// 	for i := 1; i < 1000; i++ {
// 		inputs[0] <- Message{Id: -1, Message: i}
// 	}

// 	wg.Wait()

// }

// func worker(id int, input <-chan Message, output chan<- Message, wg *sync.WaitGroup) {
// 	defer wg.Done()

// 	for in := range input {
// 		fmt.Printf("[Id:%d] from Id=%d, Message=%d\n", id, in.Id, in.Message)
// 		output <- Message{Id: id, Message: in.Message * 2}
// 	}
// }
