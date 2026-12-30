package ifelse

import "fmt"

func main() {
	fmt.Println("if else in golang")

	loginCount := 23
	var result string

	if loginCount < 10 {
		result = "regular result"
	}

	fmt.Println(result)
}
