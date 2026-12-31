package files

import (
	"fmt"
	"io"
	"io/ioutil"
	"os"
)

func main() {
	fmt.Println("welcome to file in golang")
	content := "this is need to go in a file "

	file, err : = os.Create("./mylcogofile.text")
    
	if err != nil {
		panic(err)
	}

	fmt.Println("length is: ", length)
	defer file.Close()
}


func readFile(filename string){
	databyte, err := ioutil.ReadFile(filename)
}