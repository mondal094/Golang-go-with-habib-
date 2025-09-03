package main

import "fmt"

func applyOperation(a int, b int, operation func(int, int) int) int {
	return operation(a, b)
}

func multiply(a int, b int) int {
	return a * b
}

func main() {
	result := applyOperation(5, 3, multiply)
	fmt.Println("Result:", result)
}
