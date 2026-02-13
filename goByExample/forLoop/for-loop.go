package main

import "fmt"

func main() {
	i := 1
	for i <= 3 {
		fmt.Println(i)
		i++
	}

	for j := 0; j < 3; j++ {
		fmt.Println("traditional for loop", j)
	}

	for k := range 3 {
		fmt.Println("range loop", k)
	}

	for n := range 3 {
		if n%2 == 0 {
			continue
		}
		fmt.Println("only odd", n)
	}
}
