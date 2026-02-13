package main

import (
	"fmt"
	"time"
)

type Order struct {
	TableNumber int
	PrepTime    time.Duration
}

func processOrder(order Order) {
	// simulate cooking time
	fmt.Printf("Preparing order for table %d..\n", order.TableNumber)

	time.Sleep(order.PrepTime)

	fmt.Printf("Order ready for table %d! \n\n", order.TableNumber)
}

// a goroutine is a lightweight thread that enables concurrency (not an actual thread, can run one single threaded application)
// managed by the go runtime rather than the OS.
// they are small and growable vs OS threads (fixed-size, larger stacks)
func main() {
	orders := []Order{
		{TableNumber: 1, PrepTime: 2 * time.Second},
		{TableNumber: 2, PrepTime: 3 * time.Second},
		{TableNumber: 3, PrepTime: 1 * time.Second},
		{TableNumber: 4, PrepTime: 4 * time.Second},
		{TableNumber: 5, PrepTime: 2 * time.Second},
		{TableNumber: 6, PrepTime: 5 * time.Second},
	}

	for _, order := range orders {
		go processOrder(order) // go keyword spins up a go routine
	}

	// this line to make the print statement show
	// without this, the program exits immediately after launching the goroutines.
	// this is because goroutines are asynchronous and the main function does not wait.
	// by the time the goroutine starts, the main program has already ended

	// note: since the main() exists, the entire go program is terminated
	// this means that even though the goroutines are asynchronous, they are all killed with the main function as they are part of the same process

	// if this is unintended, we will need a WaitGroup to await all goroutines to signal completion
	// OR use a Channel to wait for goroutines to send values
	fmt.Scanln()
}
