package channels

import "fmt"

func main() {
	fmt.Println("Channels - LearnCodeonline.in")
	mych := make(chan int)

	mych <- 5
	fmt.Println(<-mych)
}
