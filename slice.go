package main

import "fmt"

func main() {
	var arr = [6]string{"this", "is", "a", "go", "interview", "question"}

	fmt.Println("Total arrays size: ", arr)
	fmt.Println(len(arr))

	slice := arr[1:4] // arrays to slice
	fmt.Println(slice)

	slice2 := slice[1:3] // slice to slice
	fmt.Println(slice2)
	fmt.Println(len(slice2))
	fmt.Println(cap(slice2))

}
