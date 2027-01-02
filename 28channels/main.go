package channels

import "fmt"

func main() {
	fmt.Println("Channels - LearnCodeonline.in")
	mych := make(chan int)
	wg := &sync.WaitGroup{}




	// mych <- 5
	// fmt.Println(<-mych)

	go func(ch chan int, wg *sync.WaitGroup) {
    
      wg.done()
}(mych, wg)

go func(ch chan int, wg *sync.WaitGroup) {
	fmt.Println(<-mych)
	wg.done()
}(mych, wg)


