// channels allow go routines to send back data and communicate with the main thread
package main

import (
	"fmt"
	"time"
)

// note the direction of the arrow
func sendMessage(msgNum int, msgChan chan<- string) {
	fmt.Printf("Sending msg %d\n", msgNum)

	time.Sleep(time.Second * time.Duration(msgNum)) // simulate some work

	msg := fmt.Sprintf("Message %d sent!", msgNum)

	msgChan <- msg
}

// note the direction of the arrow
func receiveMessage(msgChan <-chan string) {
	fmt.Println("Waiting for messages...")

	for msg := range msgChan {
		fmt.Println("Received message: ", msg)
	}
}

// deadlock occurs because the main thread closes before receiveMessage completes
func main() {
	msgChan := make(chan string)

	go sendMessage(2, msgChan)
	go sendMessage(3, msgChan)

	receiveMessage(msgChan)

	close(msgChan)
}
