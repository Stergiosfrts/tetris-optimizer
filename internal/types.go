package handlers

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
