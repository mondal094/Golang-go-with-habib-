package main

import "fmt"

func main() {

	func(a int, b int) { //anoynomous function
		c := a + b
		fmt.Println(c)
	}(5, 7) // when anoynoumaous call immidietely call iife function

}

func init() {
	fmt.Println("i am init function execute first")
}
