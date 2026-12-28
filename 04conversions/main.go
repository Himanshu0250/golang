package main


import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	fmt.Println("welcome to our pizza app")
	fmt.Println("please rate our pizza between 1 to 5")


	reader := bufio.NewReader(os.Stdin)

	input, _ := reader.ReadString('\n')

	fmt.Println("thank for rating, ", input)

	numRating, err = strconv.ParseFloat(input, 64)
}