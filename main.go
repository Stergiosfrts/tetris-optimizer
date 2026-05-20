package main

import (
	"fmt"
	"os"
)

type Point struct {
	X, Y int
}

type Tetromino struct {
	Points [4]Point
	ID     rune
}

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: go run. <InputFile>")
		return
	}
	lines, err := ReadAndValidate(os.Args[1])
	if err != nil {
		fmt.Println("Usage error: False to form of terminos")
		return
	}

}
