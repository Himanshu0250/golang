package bitmorejson

import (
	"fmt"
)

type course struct {
	Name     string
	Price    int
	Platform string
	Password string
	Tags     []string
}

func main() {
	fmt.Println("welcome to bit more json")

}

func EncodeJson() {
	lcoCourse := []course{
		{"ReactJS Botcamp", 299, }
	}

}
