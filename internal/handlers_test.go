package handlers

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------
// parse.go: abs
// ---------------------------------------------------------------------

func TestAbs(t *testing.T) {
	cases := []struct {
		name string
		in   int
		want int
	}{
		{"positive", 5, 5},
		{"negative", -5, 5},
		{"zero", 0, 0},
		{"large negative", -1000, 1000},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := abs(c.in); got != c.want {
				t.Errorf("abs(%d) = %d, want %d", c.in, got, c.want)
			}
		})
	}
}

// ---------------------------------------------------------------------
// parse.go: IsConnected
// ---------------------------------------------------------------------

func TestIsConnected(t *testing.T) {
	cases := []struct {
		name   string
		points [4]Point
		want   bool
	}{
		{
			name:   "I-piece horizontal is connected",
			points: [4]Point{{0, 0}, {1, 0}, {2, 0}, {3, 0}},
			want:   true,
		},
		{
			name:   "O-piece square is connected",
			points: [4]Point{{0, 0}, {1, 0}, {0, 1}, {1, 1}},
			want:   true,
		},
		{
			name:   "T-piece is connected",
			points: [4]Point{{0, 0}, {1, 0}, {2, 0}, {1, 1}},
			want:   true,
		},
		{
			name:   "L-piece is connected",
			points: [4]Point{{0, 0}, {0, 1}, {0, 2}, {1, 2}},
			want:   true,
		},
		{
			name:   "S-piece is connected",
			points: [4]Point{{1, 0}, {2, 0}, {0, 1}, {1, 1}},
			want:   true,
		},
		{
			name:   "one point far away is not connected",
			points: [4]Point{{0, 0}, {1, 0}, {0, 1}, {5, 5}},
			want:   false,
		},
		{
			name:   "diagonal chain does not count as connected",
			points: [4]Point{{0, 0}, {1, 1}, {2, 2}, {3, 3}},
			want:   false,
		},
		{
			name:   "all four points scattered",
			points: [4]Point{{0, 0}, {5, 0}, {0, 5}, {5, 5}},
			want:   false,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := IsConnected(c.points); got != c.want {
				t.Errorf("IsConnected(%v) = %v, want %v", c.points, got, c.want)
			}
		})
	}
}

// ---------------------------------------------------------------------
// parse.go: ParseBlock
// ---------------------------------------------------------------------

func TestParseBlock_ValidSquare(t *testing.T) {
	block := []string{
		"##..",
		"##..",
		"....",
		"....",
	}

	got, err := ParseBlock(block)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := [4]Point{{0, 0}, {1, 0}, {0, 1}, {1, 1}}
	if got.Points != want {
		t.Errorf("Points = %v, want %v", got.Points, want)
	}
}

func TestParseBlock_ShiftsToZero(t *testing.T) {
	// The '#' characters start at column 1, not column 0.
	// ParseBlock should return points already normalized to (0,0).
	block := []string{
		".#..",
		".#..",
		".#..",
		".#..",
	}

	got, err := ParseBlock(block)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := [4]Point{{0, 0}, {0, 1}, {0, 2}, {0, 3}}
	if got.Points != want {
		t.Errorf("Points = %v, want %v (block was not shifted to zero)", got.Points, want)
	}
}

func TestParseBlock_WrongBlockCount(t *testing.T) {
	cases := []struct {
		name  string
		block []string
	}{
		{
			name: "only 3 hashes",
			block: []string{
				"###.",
				"....",
				"....",
				"....",
			},
		},
		{
			name: "5 hashes",
			block: []string{
				"####",
				"#...",
				"....",
				"....",
			},
		},
		{
			name: "0 hashes",
			block: []string{
				"....",
				"....",
				"....",
				"....",
			},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := ParseBlock(c.block)
			if err == nil {
				t.Fatal("expected an error, got nil")
			}
			if !strings.Contains(err.Error(), "exactly 4") {
				t.Errorf("error = %q, want mention of 'exactly 4'", err.Error())
			}
		})
	}
}

func TestParseBlock_DisconnectedBlocks(t *testing.T) {
	// Two separate dominoes: 4 '#' total, but not orthogonally connected.
	block := []string{
		"#.#.",
		"....",
		"#.#.",
		"....",
	}

	_, err := ParseBlock(block)
	if err == nil {
		t.Fatal("expected an error for disconnected piece, got nil")
	}
	if !strings.Contains(err.Error(), "not connected") {
		t.Errorf("error = %q, want mention of 'not connected'", err.Error())
	}
}

// ---------------------------------------------------------------------
// reading.go: ReadAndValidate
// ---------------------------------------------------------------------

func writeTempFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "input.txt")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}
	return path
}

func TestReadAndValidate_ValidTwoBlocks(t *testing.T) {
	content := strings.Join([]string{
		"##..",
		"##..",
		"....",
		"....",
		"", // separator
		"#...",
		"#...",
		"#...",
		"#...",
	}, "\n")

	path := writeTempFile(t, content)

	pieces, err := ReadAndValidate(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(pieces) != 2 {
		t.Fatalf("got %d pieces, want 2", len(pieces))
	}
	if pieces[0].ID != 'A' {
		t.Errorf("pieces[0].ID = %q, want 'A'", pieces[0].ID)
	}
	if pieces[1].ID != 'B' {
		t.Errorf("pieces[1].ID = %q, want 'B'", pieces[1].ID)
	}
}

func TestReadAndValidate_FileNotFound(t *testing.T) {
	_, err := ReadAndValidate("/no/such/file/should/exist.txt")
	if err == nil {
		t.Fatal("expected an error for missing file, got nil")
	}
}

func TestReadAndValidate_WrongLineLength(t *testing.T) {
	content := strings.Join([]string{
		"###", // only 3 chars, should be 4
		"#...",
		"....",
		"....",
	}, "\n")

	path := writeTempFile(t, content)

	_, err := ReadAndValidate(path)
	if err == nil {
		t.Fatal("expected an error for invalid line length, got nil")
	}
}

func TestReadAndValidate_MissingSeparator(t *testing.T) {
	content := strings.Join([]string{
		"##..",
		"##..",
		"....",
		"....",
		"XXXX", // should be an empty separator line, but isn't
	}, "\n")

	path := writeTempFile(t, content)

	_, err := ReadAndValidate(path)
	if err == nil {
		t.Fatal("expected an error for missing blank separator, got nil")
	}
	if !strings.Contains(err.Error(), "separator") {
		t.Errorf("error = %q, want mention of 'separator'", err.Error())
	}
}

func TestReadAndValidate_IncompleteFinalBlock(t *testing.T) {
	content := strings.Join([]string{
		"##..",
		"##..",
		"....",
		// only 3 lines instead of 4 — file ends abruptly
	}, "\n")

	path := writeTempFile(t, content)

	_, err := ReadAndValidate(path)
	if err == nil {
		t.Fatal("expected an error for incomplete final block, got nil")
	}
	if !strings.Contains(err.Error(), "incomplete") {
		t.Errorf("error = %q, want mention of 'incomplete'", err.Error())
	}
}

func TestReadAndValidate_InvalidPieceInsideFile(t *testing.T) {
	// 4 hashes but disconnected -> ParseBlock should reject it
	content := strings.Join([]string{
		"#.#.",
		"....",
		"#.#.",
		"....",
	}, "\n")

	path := writeTempFile(t, content)

	_, err := ReadAndValidate(path)
	if err == nil {
		t.Fatal("expected an error for an invalid (disconnected) piece, got nil")
	}
}

// ---------------------------------------------------------------------
// tetromino.go: ShiftToZero, CreateBoard
// ---------------------------------------------------------------------

func TestShiftToZero(t *testing.T) {
	in := Tetromino{
		Points: [4]Point{{2, 3}, {3, 3}, {2, 4}, {3, 4}},
		ID:     'A',
	}

	got := ShiftToZero(in)
	want := [4]Point{{0, 0}, {1, 0}, {0, 1}, {1, 1}}
	if got.Points != want {
		t.Errorf("Points = %v, want %v", got.Points, want)
	}
	if got.ID != 'A' {
		t.Errorf("ID = %q, want 'A' (ShiftToZero must not alter ID)", got.ID)
	}
}

func TestShiftToZero_AlreadyAtOrigin(t *testing.T) {
	in := Tetromino{
		Points: [4]Point{{0, 0}, {1, 0}, {2, 0}, {3, 0}},
		ID:     'B',
	}

	got := ShiftToZero(in)
	if got.Points != in.Points {
		t.Errorf("Points = %v, want unchanged %v", got.Points, in.Points)
	}
}

func TestCreateBoard(t *testing.T) {
	size := 4
	board := CreateBoard(size)

	if len(board) != size {
		t.Fatalf("len(board) = %d, want %d", len(board), size)
	}
	for y, row := range board {
		if len(row) != size {
			t.Fatalf("row %d length = %d, want %d", y, len(row), size)
		}
		for x, cell := range row {
			if cell != '.' {
				t.Errorf("board[%d][%d] = %q, want '.'", y, x, cell)
			}
		}
	}
}

// ---------------------------------------------------------------------
// solve.go: CanPlace, PlaceTetromino, RemoveTetromino
// ---------------------------------------------------------------------

func squarePiece(id rune) Tetromino {
	return Tetromino{
		Points: [4]Point{{0, 0}, {1, 0}, {0, 1}, {1, 1}},
		ID:     id,
	}
}

func lineePiece(id rune) Tetromino {
	return Tetromino{
		Points: [4]Point{{0, 0}, {1, 0}, {2, 0}, {3, 0}},
		ID:     id,
	}
}

func TestCanPlace_FitsOnEmptyBoard(t *testing.T) {
	board := CreateBoard(4)
	piece := squarePiece('A')

	if !CanPlace(board, piece, 0, 0) {
		t.Error("expected square piece to fit at (0,0) on an empty 4x4 board")
	}
}

func TestCanPlace_OutOfBounds(t *testing.T) {
	board := CreateBoard(4)
	piece := squarePiece('A')

	// (3,3) + the piece's (1,1) offset would land at (4,4), outside a 4x4 board
	if CanPlace(board, piece, 3, 3) {
		t.Error("expected square piece to NOT fit at (3,3) on a 4x4 board (out of bounds)")
	}
}

func TestCanPlace_OccupiedCell(t *testing.T) {
	board := CreateBoard(4)
	board[0][0] = 'X' // manually occupy a cell the piece needs

	piece := squarePiece('A')
	if CanPlace(board, piece, 0, 0) {
		t.Error("expected placement to fail because a cell is already occupied")
	}
}

func TestPlaceAndRemoveTetromino(t *testing.T) {
	board := CreateBoard(4)
	piece := squarePiece('A')

	board = PlaceTetromino(board, piece, 1, 1)

	wantOccupied := [][2]int{{1, 1}, {2, 1}, {1, 2}, {2, 2}}
	for _, p := range wantOccupied {
		x, y := p[0], p[1]
		if board[y][x] != 'A' {
			t.Errorf("board[%d][%d] = %q, want 'A'", y, x, board[y][x])
		}
	}

	board = RemoveTetromino(board, piece, 1, 1)
	for _, p := range wantOccupied {
		x, y := p[0], p[1]
		if board[y][x] != '.' {
			t.Errorf("after removal, board[%d][%d] = %q, want '.'", y, x, board[y][x])
		}
	}
}

// ---------------------------------------------------------------------
// solve.go: Solve
// ---------------------------------------------------------------------

func TestSolve_SinglePieceExactFit(t *testing.T) {
	board := CreateBoard(2)
	pieces := []Tetromino{squarePiece('A')}

	if !Solve(pieces, board, 0) {
		t.Fatal("expected Solve to succeed: a 2x2 square piece exactly fills a 2x2 board")
	}

	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			if board[y][x] != 'A' {
				t.Errorf("board[%d][%d] = %q, want 'A'", y, x, board[y][x])
			}
		}
	}
}

func TestSolve_ImpossibleFit(t *testing.T) {
	board := CreateBoard(2)
	// A 4-long straight line cannot fit anywhere on a 2x2 board.
	pieces := []Tetromino{lineePiece('A')}

	if Solve(pieces, board, 0) {
		t.Fatal("expected Solve to fail: a straight 4-piece cannot fit on a 2x2 board")
	}
}

func TestSolve_TwoPiecesFitWithRoomToSpare(t *testing.T) {
	board := CreateBoard(4)
	pieces := []Tetromino{squarePiece('A'), squarePiece('B')}

	if !Solve(pieces, board, 0) {
		t.Fatal("expected Solve to succeed: two 2x2 squares easily fit on a 4x4 board")
	}
}

func TestSolve_EmptyPieceListIsTriviallySolved(t *testing.T) {
	board := CreateBoard(2)
	if !Solve(nil, board, 0) {
		t.Error("expected Solve to return true immediately when there are no pieces to place")
	}
}
