package main

import "fmt"

type user struct {
	name string
	age  int
}

func main() {
	var user1 user

	user1 = user{
		name: "tamal",
		age:  28,
	}

	fmt.Println(user1.name)
	fmt.Println(user1.age)

}
