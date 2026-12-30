package structs

import "fmt"

func main() {
	fmt.Println("structs in golang")
	// no inheritance in golang, No supoer or parent
	himanshu := User{"himanshu", "himanshu@go.dev", true, 15}
	fmt.Println(himanshu)
	fmt.Printf("himanshu details are : %+v\n", himanshu)
	fmt.Printf("Name is %v and email is %v ", himanshu)
}

type User struct {
	Name   string
	Email  string
	Status bool
	Age    int
}
