package main

import "fmt"

func main() {
	x := 10
	if true {
		x = x + 5 // ✅ Just update the outer variable
		fmt.Println(x)
	}
	fmt.Println(x)
}
