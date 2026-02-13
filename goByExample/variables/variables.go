package main

import (
	"fmt"
	"math"
)

func main() {
	// variables are mutable
	var a = "some string"
	fmt.Println(a)

	// multiple variables declaration
	var b, c int = 1, 2
	fmt.Println(b, c)

	f := "declare and initialize"
	fmt.Println(f)

	// constants are immuatable
	const s string = "some string"
	// s = "another string" will fail

	// A numeric constant has no type until given, e.g explicit conversion
	const n = 5000000
	const d = 3e20 / n
	fmt.Println(d)
	fmt.Println(int64(d))

	// math.Sin expect float64, but using n has no error
	// because n has been given a type by using it in a context that requires one.
	fmt.Println(math.Sin(n))

}
