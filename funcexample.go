package main

import "fmt"

func add(a int, b int) {
	r := a - b
	fmt.Println("result of two interger number:", r)
}

func main() {
	add(12, 23)
}
