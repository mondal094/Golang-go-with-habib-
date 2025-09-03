package main

import "fmt"

// General function that accepts any operation
func applyOperation(a int, b int, operation func(int, int) int) int {
	return operation(a, b)
}

func main() {
	// যোগ ফাংশন (Addition)
	add := func(x int, y int) int {
		return x + y
	}

	// বিয়োগ ফাংশন (Subtraction)
	subtract := func(x int, y int) int {
		return x - y
	}

	// গুণ ফাংশন (Multiplication)
	multiply := func(x int, y int) int {
		return x * y
	}

	// ভাগ ফাংশন (Division)
	divide := func(x int, y int) int {
		if y != 0 {
			return x / y
		}
		return 0 // ভাগ ০ দিয়ে করা যায় না
	}

	// ফলাফল প্রিন্ট করা
	fmt.Println("যোগ:", applyOperation(20, 10, add))        // 30
	fmt.Println("বিয়োগ:", applyOperation(20, 10, subtract)) // 10
	fmt.Println("গুণ:", applyOperation(20, 10, multiply))   // 200
	fmt.Println("ভাগ:", applyOperation(20, 10, divide))     // 2
}
