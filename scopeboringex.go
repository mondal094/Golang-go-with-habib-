package main

import "fmt"

var a = 20
var b = 30

func printnum(num int) {
	fmt.Println(num)

}

func add(a int, b int) {
	result := a + b
	printnum(result)
}

func main() {
	add(a, b)
}
