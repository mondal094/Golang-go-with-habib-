package main

import "fmt"

func sum() {
	add(8, 8)
}

func add(a, b int) {
	fmt.Println(a + b)

}
func main() {
	sum()

	add := func(num1, num2 int) {
		rusult := num1 + num2
		fmt.Println("shadowing function working here:", rusult)
	}
	add(5, 5)
	add(3, 3)
}
func init() {
	fmt.Println("i will execute first, i am the init function")

}
