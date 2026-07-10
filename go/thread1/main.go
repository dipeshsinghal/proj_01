package main

import (
	"fmt"
	"time"
)

func printMessage(text string) {
	for i := 1; i <= 3; i++ {
		fmt.Println(text, i)
		time.Sleep(100 * time.Millisecond)
	}
}

func main() {
	// Spins up a new thread for this function
	go printMessage("Thread A")

	// Runs concurrently in the main thread
	printMessage("Main Thread")
}
