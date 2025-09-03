package main

import "fmt"

type User struct {
	name string
	age  int
}

func main() {
	var user1 User

	user1 = User{
		name: "tamal",
		age:  29,
	}

	fmt.Println("name", user1.name)
	fmt.Println("age", user1.age)
}
