package main

import "fmt"

func main() {
	age := 18

	if age > 18 {
		fmt.Println("you will get licence")
	} else if age < 18 {
		fmt.Println("you can apply, not get licence")
	} else {
		fmt.Println("you are ready for lincence")
	}
}
