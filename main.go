package main

import (
	"fmt"
	"os"

	handlers "main.go/internal"
)

// Point represents a single 2D coordinate cell on the grid matrix.
type Point struct {
	X, Y int
}

// Tetromino represents a fully validated tetris piece,
// composed of exactly 4 tracking points and a unique uppercase letter ID.
type Tetromino struct {
	Points [4]Point
	ID     rune
}

func main() {
	// Ensure the user provided exactly one command-line argument (the input file path)
	if len(os.Args) != 2 {
		fmt.Println("Usage: go run . <InputFile>")
		os.Exit(1)
	}

	// Read, parse, and validate all tetromino blocks from the provided file
	lines, err := handlers.ReadAndValidate(os.Args[1])
	if err != nil {
		fmt.Println("Error:", err) // It will print the error
		os.Exit(1)                 // Stops the program
	}

	// Determine the minimum theoretical square board size needed to fit all shapes.
	// Each tetromino occupies exactly 4 cells, so Total Area = len(lines) * 4.
	// Determine the minimum theoretical square board size needed to fit all shapes.
	// Each tetromino occupies exactly 4 cells, so Total Area = len(lines) * 4.
	startingSize := 2
	for startingSize*startingSize < len(lines)*4 {
		startingSize++
	}

	// Initialize the square matrix grid filled with '.' using the calculated starting size
	finalBoard := handlers.CreateBoard(startingSize)

	// Keep trying to solve, expanding the board only when ALL combinations fail.
	// We pass '0' as the third argument to start with the first tetromino.
	for !handlers.Solve(lines, finalBoard, 0) {
		finalBoard = handlers.ResizeBoard(finalBoard)
	}

	// Output the final solved grid configuration to the standard output
	handlers.PrintBoard(finalBoard)
}
