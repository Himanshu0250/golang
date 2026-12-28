package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("welcome to the time study of golang")

	presentTime := time.Now()
	fmt.Println(presentTime.Format("01-02-2006"))
}


