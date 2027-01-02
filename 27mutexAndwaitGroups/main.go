package mutexandwaitgroups

import "fmt"

func main() {
	fmt.Println("Race condition - LearnCodeonline.in")

	var score = []int{0}

	go func() {
		fmt.Println("One R")
		score = append(score, 1)
	}()
	go func() {
		fmt.Println("Two R")
		score = append(score, 2)

	}()
}
