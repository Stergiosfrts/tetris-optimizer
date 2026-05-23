# PRD — Tetris-optimizer

## 1. Problem Statement
This tool processes a list of tetrominoes from a text file and calculates the smallest possible square arrangement where all pieces fit without overlapping.

## 2. CLI Contract
**Command:** `go run . <inputFile>`

*   **Missing arguments:** The program must display an error message explaining the correct usage and exit.
*   **Missing input file:** The program must print `ERROR` and exit.
*   **Malformed input/file:** The program must print `ERROR` if the file format is incorrect, if tetrominoes are invalid, or if the file is empty.

## 3. Transformation Functions

### 3.1 Tetromino Parser
Converts the 4x4 text block representation into an internal coordinate system.
*   *Example:* `..## \n ..##` -> `[(2,0), (3,0), (2,1), (3,1)]` (normalized).

### 3.2 Normalization
Shifts the tetromino coordinates so the top-leftmost cell is at `(0,0)`.
*   *Example:* A shape with raw coordinates `(2,1), (3,1), (2,2), (3,2)` becomes `(0,0), (1,0), (0,1), (1,1)`.

### 3.3 Square Solver (Backtracking)
Iteratively attempts to place all tetrominoes into a square of size S x S, starting from S = ceil(sqrt(4N)).
*   *Example:* If placing 'A' and 'B' in a 3x3 grid fails, increment S to 4 and retry.

### 3.4 Labeling
Assigns uppercase Latin letters sequentially to each tetromino ('A', 'B', 'C'...).
*   *Example:* The 1st input tetromino is assigned 'A', the 2nd is 'B', etc.

## 4. Non-Goals
*   Building a GUI (Command Line Interface only).
*   Supporting custom tetromino shapes (only standard tetrominoes are assumed).
*   Optimizing for performance beyond basic backtracking.

## 5. Acceptance Criteria

### Audit Cases
*   **Audit Case 1:** Input contains exactly 1 valid tetromino (result: 2x2 square).
*   **Audit Case 2:** Input contains multiple pieces that fit perfectly in a 4x4 square.
*   **Audit Case 3:** Input file contains invalid characters or broken 4x4 patterns (result: `ERROR`).
*   **Audit Case 4:** Input file contains non-adjacent blocks (result: `ERROR`).

### Extra Golden Tests
*   **Test 1:** A file with 6+ tetrominoes requiring a larger square (e.g., 5x5).
*   **Test 2:** All pieces are the same shape.
*   **Test 3:** Pieces must be placed in a configuration that requires significant backtracking.

## 6. Architecture
**We choose:** **Pipeline**
**Because:** The problem follows a linear logical flow: Read File -> Validate/Parse -> Normalize -> Solve (Backtrack) -> Print. Each stage transforms the data for the next.
**Tradeoffs we accept:** We sacrifice high-speed memory pooling for code readability and modularity.

**Sketch:**
```text
[File] -> [Scanner] -> [Parser] -> [Solver] -> [Stdout]