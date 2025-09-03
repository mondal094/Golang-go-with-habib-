package main

import "fmt"

func main() {

	add := func(a int, b int) { // function expression assign a function in an variable.
		c := a + b
		fmt.Println(c)
	}
	add(7, 9)

}

func init() {
	fmt.Println("i am init function execute first")
}
