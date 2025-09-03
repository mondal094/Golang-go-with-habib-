package main

import "fmt"

func main() {
	var m = 30

	p := &m

	fmt.Println("Memory address of M is ", &m)
	fmt.Println("Value of M is ", *p)
}
