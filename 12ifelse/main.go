package ifelse

import "fmt"

func main() {
	fmt.Println("if else in golang")

	loginCount := 23
	var result string

	if loginCount < 10 {
		result = "regular result"
	} else if loginCount > 10 {
		result = "Watch out"
	} else {
		result = "exactly 10 login count"
	}

	fmt.Println(result)
}
