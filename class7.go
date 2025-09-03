package main

import "fmt"

func add(num1 int, num2 int) int {
	sum := num1 + num2
	fmt.Println("ফাংশনের ভিতরে যোগফল:", sum)
	return sum
}

func main() {
	a := 10
	b := 20

	result := add(a, b)
	fmt.Println("main ফাংশনে রিটার্ন মান:", result)
}
