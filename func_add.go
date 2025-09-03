package main

import "fmt"

func sum(num1 int, num2 int) {
	sum := num1 + num2
	fmt.Println(sum)
}

func main() {
	a := 5
	b := 6
	sum(a, b)

}
