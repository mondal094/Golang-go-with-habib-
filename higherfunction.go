package main

import "fmt"

func processOperation(a int, b int, op func(int, int)) {
	op(a, b)

	fmt.Println(a, b)
}

func add(x int, y int) {
	z := x + y
	fmt.Println(z)
}

func main() {
	processOperation(2, 5, add)
}
