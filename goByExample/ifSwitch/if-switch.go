package main

import "fmt"

func main() {
	isValid := false

	if isValid {
		println("isValid")
	} else {
		println("isNotValid")
	}

	i := 2
	switch i {
	case 1:
		println("one")
	case 2:
		println("two")
	default:
		println("ah yes")
	}

	// checking type with switch, common use case:
	whatAmI := func(i interface{}) {
		switch t := i.(type) {
		case bool:
			println("is boolean")
		case int:
			println("is int")
		default:
			fmt.Printf("idk %T\n", t)
		}
	}

	whatAmI(true)
	whatAmI(1)
	whatAmI("asdasdasd")
}
