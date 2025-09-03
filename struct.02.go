package main

import "fmt"

type User struct {
	name string
	age  int
}

func prientuserdetails(usr User) {
	fmt.Println(usr.name)
	fmt.Println(usr.age)

}
func main() {
	var user1 User

	user1 = User{
		name: "tamal",
		age:  28,
	}

	prientuserdetails(user1)

	user2 := User{
		name: "mondal",
		age:  30,
	}

	prientuserdetails(user2)

}
