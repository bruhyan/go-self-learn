package main

import (
	"fmt"
	"sync"
	"time"
)

type Order struct {
	TableNumber int
	PrepTime    time.Duration
}

func processOrder(waiterID int, order Order) {
	// simulate cooking time
	fmt.Printf("Waiter %d: Preparing order for table %d..\n", waiterID, order.TableNumber)

	time.Sleep(order.PrepTime)

	fmt.Printf("Waiter %d: Order ready for table %d! \n\n", waiterID, order.TableNumber)
}

func main() {
	orders := []Order{
		{TableNumber: 1, PrepTime: 2 * time.Second},
		{TableNumber: 2, PrepTime: 3 * time.Second},
		{TableNumber: 3, PrepTime: 1 * time.Second},
		{TableNumber: 4, PrepTime: 4 * time.Second},
		{TableNumber: 5, PrepTime: 2 * time.Second},
		{TableNumber: 6, PrepTime: 5 * time.Second},
	}

	wg := sync.WaitGroup{}

	for waiterID, order := range orders {

		// even better: use wg.Go, no need defer wg.Done()
		wg.Go(func() {
			processOrder(waiterID, order)
		})

		// anonymous function. cleaner approach than registering wg with fixed size
		// go func() {
		// 	defer wg.Done()
		// 	processOrder(waiterID, order)
		// }()
	}

	wg.Wait()
	fmt.Println("All orders done")
}

// alternative
// func main() {
// 	orders := []Order{
// 		{TableNumber: 1, PrepTime: 2 * time.Second},
// 		{TableNumber: 2, PrepTime: 3 * time.Second},
// 		{TableNumber: 3, PrepTime: 1 * time.Second},
// 		{TableNumber: 4, PrepTime: 4 * time.Second},
// 		{TableNumber: 5, PrepTime: 2 * time.Second},
// 		{TableNumber: 6, PrepTime: 5 * time.Second},
// 	}

// 	wg := sync.WaitGroup{}
// 	wg.Add(len(orders))

// 	for waiterID, order := range orders {
// 		go processOrder(waiterID, order, wg) // pass in the wg pointer and defer the .Done() inside
// 	}

// 	wg.Wait()
// 	fmt.Println("All orders done")
// }
