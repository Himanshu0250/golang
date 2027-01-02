package goroutines

import "fmt"

func main() {
	greeter("hello")
}

func greeter(s string) {
	for i := 0; i < 6; i++ {
		fmt.Println(s)
	}
}
