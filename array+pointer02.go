package main

import "fmt"

func print(number *[3]string) {
	fmt.Println(number)

}

func main() {
	arr := [3]string{"i", "love", "you"}
	print(&arr)
}
