package main

import "fmt"

func main() {
	fmt.Println("welcome to pointer class")

	// var ptr *int

	// fmt.Println("value of the pointer is", ptr)
	myNumber := 23

	var ptr = &myNumber

	fmt.Println("value of the pointer is ", ptr)
	fmt.Println("value of the pointer is ", *ptr)

	*ptr = *ptr + 2
	fmt.Println("New value is: ", myNumber)
}
