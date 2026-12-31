package url

import "fmt"

const myurl string = "https://lco.dev:3000/learn?coursename=reactjs&payment"

func main() {
	fmt.Println("welcome to handling URLs in golang")
	fmt.Println(myurl)
}
