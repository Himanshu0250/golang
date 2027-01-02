package goroutines

import "fmt"

func main() {
	go greeter("hello")
	greeter("world")
}

func greeter(s string) {
	for i := 0; i < 6; i++ {
		fmt.Println(s)
	}
}
