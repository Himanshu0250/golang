package main

import (
	"bufio"
	"fmt"
	"os"
)

const LoginToken string = "ghabbhhjd" // public

func main() {
	var username string = "Himanshu"
	fmt.Println(username)
	fmt.Printf("varibale is of type: %T \n", username)

	var isLoggedIn bool = false
	fmt.Println(isLoggedIn)
	fmt.Printf("varibale is of type: %T \n", isLoggedIn)

	var smallVal uint8 = 255
	fmt.Println(smallVal)
	fmt.Printf("varibale is of type: %T \n", smallVal)

	var smallFloat float32 = 255.347623423787234623476
	fmt.Println(smallFloat)
	fmt.Printf("varibale is of type: %T \n", smallFloat)

	// default values and some aliases
	var anotherVariable int
	fmt.Println(anotherVariable)
	fmt.Printf("varibale is of type: %T \n", anotherVariable)

	// implicit type

	var website = "learncodeline.in"
	fmt.Println(website)

	// no var style

	numberofUser := 300000
	fmt.Println((numberofUser))

	fmt.Println(LoginToken)
	fmt.Printf("varibale is of type: %T \n", LoginToken)

	welcome := "welcome to user input"
	fmt.Println(welcome)

	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Enter the rating for our pizza:")

	// comma ok // err ok

	input, _ := reader.ReadString('\n')
	fmt.Println("Thanks for rating, ", input)
	fmt.Printf("type of rating is, ", input)

	

}
