package chessboard

// File stores if a square is occupied by a piece - this will be a slice of bools
type File []bool

// Chessboard contains a map of eight Files, accessed with keys from "A" to "H"
type Chessboard map[string]File

// CountInFile returns how many squares are occupied in the chessboard,
// within the given file.
func CountInFile(cb Chessboard, file string) int {
	f, exists := cb[file]
	if !exists {
		return 0
	}

	count := 0
	for _, occupied := range f {
		if occupied {
			count++
		}
	}
	return count
}

// CountInRank returns how many squares are occupied in the chessboard,
// within the given rank.
func CountInRank(cb Chessboard, rank int) int {
	// Chess ranks are usually 1-indexed (1 to 8).
	// Slices are 0-indexed, so rank 1 maps to slice index 0.
	if rank < 1 || rank > 8 {
		return 0
	}
	idx := rank - 1

	count := 0
	// Loop through every file row ("A" through "H") to check that specific rank index
	for _, file := range cb {
		// Defensive check in case a file slice doesn't have 8 elements
		if idx < len(file) && file[idx] {
			count++
		}
	}
	return count
}

// CountAll should count how many squares are present in the chessboard.
func CountAll(cb Chessboard) int {
	totalSquares := 0
	for _, file := range cb {
		totalSquares += len(file)
	}
	return totalSquares
}

// CountOccupied returns how many squares are occupied in the chessboard.
func CountOccupied(cb Chessboard) int {
	count := 0
	for _, file := range cb {
		for _, occupied := range file {
			if occupied {
				count++
			}
		}
	}
	return count
}
