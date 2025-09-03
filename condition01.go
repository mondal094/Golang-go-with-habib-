package main

import "fmt"

func main() {
	password := "12345678"
	if len(password) > 7 {
		fmt.Println("password correct, login")
	} else {
		fmt.Println("Password not valid")
	}

}
