package main

import "fmt"

func main() {
	fmt.Println("Welcome to slices in go")


	var fruitList = []string{"Apple", "Peach", "Lichi"}
	fmt.Printf("type of the fruitList is %T\n", fruitList)
     

	fruitList = append(fruitList, "Mango", "Banana")
	fmt.Println(fruitList)

	fruitList = append(fruitList[1:])
	fmt.Println(fruitList)
	
}