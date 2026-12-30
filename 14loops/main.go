package loops

import (
	"fmt"
	"strconv"
	"strings"
)


func main() {
	fmt.Println("welcome to loops in golang")

	days := []string{"sunday", "Monday", "tuesday", "wednesday", "friday", "saturday"}

	fmt.Println(days)

	for d := 0; d < len(days) ++d {
		fmt.Println(days[d])
	}

}