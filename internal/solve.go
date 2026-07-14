package handlers

import "fmt"

// Solve tries to recursively place all tetrominos onto the board using backtracking.
// It returns true if a valid configuration for ALL pieces is found, otherwise false.
func Solve(lines []Tetromino, finalBoard [][]rune, index int) bool {
	// Base Case: If we have successfully placed all tetrominos, we are done!
	if index == len(lines) {
		return true
	}
	tetromin := lines[index]
	// Scan the entire board row by row (y) and column by column (x)
	for y := 0; y < len(finalBoard); y++ {
		for x := 0; x < len(finalBoard); x++ {
			// Check if the current tetromino fits at the (x, y) offset
			if CanPlace(finalBoard, tetromin, x, y) {
				// 1. PLACE: Safely draw the tetromino onto the matrix
				finalBoard = PlaceTetromino(finalBoard, tetromin, x, y)

				// 2. RECURSE: Try to place the NEXT tetromino (index + 1)
				if Solve(lines, finalBoard, index+1) {
					return true // If it succeeds down the line, pass the success up!
				}

				// 3. BACKTRACK: If the next pieces failed to fit anywhere,
				// erase the current tetromino and try the next available (x, y) slot.
				finalBoard = RemoveTetromino(finalBoard, tetromin, x, y)
			}
		}
	}

	// If we tried every single position on the current board and couldn't solve it
	return false
}

// CanPlace checks if all 4 points of a tetromino fit inside the board boundaries
// and landing positions are empty (marked by '.').
func CanPlace(board [][]rune, t Tetromino, startX, startY int) bool {
	for i := 0; i < 4; i++ {
		posX := startX + t.Points[i].X
		posY := startY + t.Points[i].Y

		if posY >= 0 && posY < len(board) && posX >= 0 && posX < len(board) {
			// Check if the slot is free using matrix notation [row][col] -> [y][x]
			if board[posY][posX] == '.' {
				continue
			}
		}
		// If any point is out of bounds or the spot is already taken, reject placement
		return false
	}
	return true
}

// PlaceTetromino draws the tetromino's ID onto the board using the validated starting offset.
func PlaceTetromino(board [][]rune, t Tetromino, startX int, startY int) [][]rune {
	for i := 0; i < 4; i++ {
		// FIX: Added startX and startY offsets so the piece is drawn
		// where CanPlace found room, instead of its raw blueprint coordinates.
		posX := startX + t.Points[i].X
		posY := startY + t.Points[i].Y
		board[posY][posX] = t.ID
	}
	return board
}

// ResizeBoard generates a new empty board that is 1 unit larger in dimensions
// and copies all existing placed elements from the old board.
func ResizeBoard(board [][]rune) [][]rune {
	newBoard := CreateBoard(len(board) + 1) // Creates a fresh, larger board filled with '.'
	return newBoard
}

// PrintBoard outputs the final state of the grid row-by-row to the standard output.
func PrintBoard(board [][]rune) {
	for y := 0; y < len(board); y++ {
		for x := 0; x < len(board); x++ {
			fmt.Print(string(board[y][x])) // Cast rune to string for proper character visualization
		}
		fmt.Println()
	}
}

func RemoveTetromino(board [][]rune, t Tetromino, startX int, startY int) [][]rune {
	for i := 0; i < 4; i++ {
		posX := startX + t.Points[i].X
		posY := startY + t.Points[i].Y
		board[posY][posX] = '.'
	}
	return board
}
