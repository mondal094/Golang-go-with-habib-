package main

import "fmt"

func main() {
	a := 21
	b := 21

	if true {
		a := 12
		b = 12

		fmt.Println("local scope", a)
		fmt.Println("local scope", b)
	}

	fmt.Println("outer scope", a, b)

}
