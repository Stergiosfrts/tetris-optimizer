package handlers

// ShiftToZero normalizes a tetromino's coordinates by shifting it
// to the top-left corner (0,0). This provides a predictable baseline for placement.
func ShiftToZero(t Tetromino) Tetromino {
	Xmin := t.Points[0].X
	Ymin := t.Points[0].Y

	// Scan all 4 points to find the minimum X and Y boundaries
	for _, point := range t.Points {
		if point.X < Xmin {
			Xmin = point.X
		}
		if point.Y < Ymin {
			Ymin = point.Y
		}
	}

	// Shift each point by subtracting the offsets to align the piece with (0,0)
	for i := 0; i < 4; i++ {
		t.Points[i].X = t.Points[i].X - Xmin
		t.Points[i].Y = t.Points[i].Y - Ymin
	}
	return t
}

// CreateBoard dynamically allocates a square 2D slice of runes
// with the specified size and initializes all cells with an empty marker ('.').
func CreateBoard(size int) [][]rune {
	board := make([][]rune, size)
	for i := range board {
		board[i] = make([]rune, size)
		for j := range board[i] {
			board[i][j] = '.' // Initialize every cell as an empty slot
		}
	}
	return board
}
