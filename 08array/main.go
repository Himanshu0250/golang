package array

import "fmt"

func main() {
	fmt.Println("welcome to arrya in golang")

	var fruitList [4]string

	fruitList[0] = "apple"
	fruitList[1] = "Peach"
	fruitList[3] = "Lichi"

	fmt.Println("fruits list is :", fruitList)
	fmt.Println("fruit list is:", len(fruitList)) // 4
}
