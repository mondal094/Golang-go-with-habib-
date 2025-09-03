package main

import "fmt"

func main() {
	var m = 30
	fmt.Println("value of M is ", m)

	p := &m

	*p = 50
	fmt.Println("change Value of M is ", *p)
}
