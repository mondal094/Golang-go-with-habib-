package main

import "fmt"

func main() {
	arr := [3]string{"hello", "tamal", "Mondal"}
	for item := 0; item < len(arr); item++ {
		fmt.Println("item:", arr[item])
	}
}
