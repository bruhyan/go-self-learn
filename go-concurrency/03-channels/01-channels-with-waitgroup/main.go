package main

import (
	"fmt"
	"sync"
	"time"
)

// note the direction of the arrow
// channels are reference types so can pass by value
// wg is a struct value type so must be passed by pointer
func sendMessage(msgNum int, msgChan chan<- string, wg *sync.WaitGroup) {
	fmt.Printf("Sending msg %d\n", msgNum)

	time.Sleep(time.Second * time.Duration(msgNum)) // simulate some work

	msg := fmt.Sprintf("Message %d sent!", msgNum)

	msgChan <- msg

	wg.Done()
}

// note the direction of the arrow
func receiveMessage(msgChan <-chan string) {
	fmt.Println("Waiting for messages...")

	for msg := range msgChan {
		fmt.Println("Received message: ", msg)
	}
}

func main() {
	// didNotWaitForReceiver()
	waitForReceiverAsWell()
}

func didNotWaitForReceiver() {
	msgChan := make(chan string)
	wg := sync.WaitGroup{}
	wg.Add(2) // register 2 go routines

	go sendMessage(2, msgChan, &wg)
	go sendMessage(3, msgChan, &wg)

	go func() {
		receiveMessage(msgChan)
	}()

	wg.Wait()
	close(msgChan)

	fmt.Println("Work done!")
	fmt.Scanln() // keep the program running
}

// output:
// Waiting for messages...
// Sending msg 2
// Sending msg 3
// Received message:  Message 2 sent!
// Work done!
// Received message:  Message 3 sent!

// why is that?
// because wg.Wait() only waits for the senders to finish, not receiver
// to address that, you need to register the receiver to the wait group as well

func waitForReceiverAsWell() {
	msgChan := make(chan string)
	wg := sync.WaitGroup{}
	wg.Add(2) // register 2 senders

	go sendMessage(2, msgChan, &wg)
	go sendMessage(3, msgChan, &wg)

	go func() {
		wg.Wait()      // wait for senders to finish
		close(msgChan) // then close the channel
	}()

	receiveMessage(msgChan) // block here until channel close, for loop waits for message to arrive and doesnt exit until channel is closed

	fmt.Println("Work done!")
	fmt.Scanln() // keep the program running
}
