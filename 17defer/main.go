package main

import "fmt"

func main() {
	fmt.Println("hello,")
	defer fmt.Println("world")
	defer fmt.Println("one")
	defer fmt.Println("two")
	defer fmt.Println("three")

}
