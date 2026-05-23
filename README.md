# 🧩 Tetromino Optimizer

A command-line tool written in Go that reads a sequence of Tetromino pieces from a text file, validates them, and optimally places them onto the smallest possible square grid. 

## 🚀 Overview

The program calculates the theoretical minimum board size based on the total area of the provided pieces. It then uses a **Recursive Backtracking algorithm** to find the perfect arrangement. It exhaustively tries different placement combinations, moving pieces around if necessary. Only if it is mathematically impossible to fit all pieces in the current grid, the board dynamically expands by 1x1, and the algorithm tries again until the absolute optimal solution is found.

## ✨ Features

* **Advanced Backtracking:** Guarantees the smallest possible square grid by intelligently exploring all combinations, overcoming the limitations of a standard greedy approach.
* **Strict Validation:** Checks for correct 4x4 block formatting, proper spacing, and ensures that all pieces are valid, orthogonally connected tetrominoes (exactly 4 blocks).
* **Coordinate Normalization:** Automatically shifts pieces to the `(0,0)` origin for consistent boundary checking.
* **Dynamic Grid Resizing:** Intelligently scales the board only when every possible configuration fails, optimizing space.
* **Sequential Lettering:** Automatically assigns uppercase letters (A, B, C...) to each piece based on their input order.

## 🛠️ Usage

To run the program, you need to have [Go](https://go.dev/) installed on your system. Run the following command in your terminal, providing a valid text file as an argument:

```bash
go run . <InputFile.txt>
```

## 📄 Input File Format

The input file must contain tetrominoes represented by # for blocks and . for empty spaces.

Each piece must be within a 4x4 grid.

Pieces must be separated by exactly one empty line.

Example (sample.txt):

```bash
...#
...#
...#
...#

....
....
....
####
```

## 💻 Output Example

The program will output the final solved grid to the terminal, filling empty spots with . and representing the pieces with their respective assigned IDs:

```Plaintext
ABBBB.
ACCCEE
AFFCEE
A.FFGG
HHHDDG
.HDD.G
```

## ⚠️ Error Handling
The program handles bad inputs gracefully. It will print an error and exit if it encounters:

 - Missing command-line arguments.

 - Invalid file formats, missing empty lines, or corrupted 4x4 matrices.

 - Disconnected pieces (e.g., diagonal blocks) or pieces with more/less than 4 blocks.

## 👨‍💻 Author
FOURLATARAS STERGIOS