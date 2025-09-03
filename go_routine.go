package main

import (
	"fmt" "time"
)

func printhello(num int) {
	fmt.Println("hello mondal", num)
}
func main() {
	go printhello(1)
	go printhello(2)
	go printhello(3)
	go printhello(4)
	go printhello(5)

	time.sleep(5*time.second)
}
