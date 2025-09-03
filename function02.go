package main

import "fmt"

func printquota() {
	fmt.Println("Education must be free")
}

func sayhello(name string) {
	fmt.Println("welcome to the golang course,", name)
}

func main() {
	printquota()
	sayhello("tamal")
}
