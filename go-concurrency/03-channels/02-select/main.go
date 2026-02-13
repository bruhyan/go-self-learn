// select enables concurrent handling of multiple channels without forcing a predetermined order.
// this allows Go to multiplex across channels.
package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	// sequentialBlocking()
	concurrentWithSelect()
}

/*
Sequential blocking:
although it looks like the goroutines will print seperately on their on timings,
the output looks something like this instead:
Hello
123
Hello
123
Hello
123

The loop first waits for a string from the strings channel, then a number from the int channel.
It must receive both in that exact order before starting the next iteration
*/
func sequentialBlocking() {
	intChan := make(chan int)
	stringChan := make(chan string)

	go func() {
		for {
			intChan <- 123
			time.Sleep(time.Millisecond * 200)
		}
	}()

	go func() {
		for {
			stringChan <- "Hello"
			time.Sleep(time.Second * 2)
		}
	}()

	// cares about order, hence will wait for one channel after the other.
	for {
		fmt.Println(<-stringChan)
		fmt.Println(<-intChan)
	}
}

func concurrentWithSelect() {
	intChan := make(chan int)
	stringChan := make(chan string)

	go func() {
		for {
			intChan <- 123
			time.Sleep(time.Millisecond * 200)
		}
	}()

	go func() {
		for {
			stringChan <- "Hello"
			time.Sleep(time.Second * 2)
		}
	}()

	// set a timeout to cancel the main thread after 3 seconds
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()

	// select waits on all channels simultaneously, executing whichever is ready.
	// does not care about order
	for {
		select {
		case msg := <-stringChan:
			fmt.Println(msg)
		case msg := <-intChan:
			fmt.Println(msg)
		case <-ctx.Done():
			fmt.Println("Context cancelled: ", ctx.Err())
			return
		}
	}
}
