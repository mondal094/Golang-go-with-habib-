package main

import "fmt"

func main() {
	a := []int{1, 2, 3, 4}
	b := a[:2]
	c := a[2:]
	b = append(b, 99)
	c[0] = 88
	fmt.Println("a:", a)
	fmt.Println("b:", b)
	fmt.Println("c:", c)
}
