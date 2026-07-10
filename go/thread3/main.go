package main

import "fmt"

func calculateSquare(number int, ch chan int) {
	// Send the data back into the channel
	ch <- number * number 
}

func main() {
	// Create an integer channel
	dataChannel := make(chan int) 

	// Start the thread
	go calculateSquare(5, dataChannel)

	// Receive data from the channel (blocks until data is ready)
	result := <-dataChannel 

	fmt.Println("Result from thread:", result)
}