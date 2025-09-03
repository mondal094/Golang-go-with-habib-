package main

import "fmt"

func main() {
	var arr1 = [3]int{1, 3, 4}
	arr2 := [4]string{"tamal", "mondal", "ramkanta"}

	fmt.Println(arr1)
	fmt.Println(arr2)
	fmt.Println(len(arr2))
	fmt.Println(cap(arr1))

}
