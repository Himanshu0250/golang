package structs

import "fmt"

func main() {
	fmt.Println("structs in golang")
	// no inheritance in golang, No supoer or parent
}

type user struct {
	Name   string
	Email  string
	status bool
	Age    int
}
