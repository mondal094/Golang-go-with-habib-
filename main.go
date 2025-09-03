package main

import "fmt"

var (
	a = 50
	b = 60
)

func add(num1 int, num2 int) {

	p := num1 + num2
	fmt.Println(p)
}

func main() {
	X := 10
	Y := 20

	add(X, Y)
	add(X, a)
	add(X, b)
	add(Y, a)
	add(Y, b)

}
