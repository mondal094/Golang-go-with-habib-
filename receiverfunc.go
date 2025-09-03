package main

import "fmt"

type User struct {
	name string
	age  int
}

func PrintUserDetails(usr User) {
	fmt.Println(usr.name)
	fmt.Println(usr.age)
}
func (usr User) PrintDetails() {
	fmt.Println("name", usr.name)
	fmt.Println("age", usr.age)
}

func (usr User) call(a int) {
	fmt.Println(a)
}

func main() {
	var user1 User

	user1 = User{

		name: "habib",
		age:  29,
	}

	user1.PrintDetails()
	user1.call(10)

	user2 := User{
		name: "tamal",
		age:  31,
	}
	PrintUserDetails(user2)
}
