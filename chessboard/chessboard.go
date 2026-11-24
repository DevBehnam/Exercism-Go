package chessboard

// a column, 8 bools for 1-8
type File []bool

// maps "A"-"H" to their Files
type Chessboard map[string]File

// CountInFile returns how many squares are occupied in the chessboard,
// within the given file.
func CountInFile(cb Chessboard, file string) int {
	occupied := 0
	for _, f := range cb[file] {
		if f {
			occupied += 1
		}
	}
	return occupied
}

// CountInRank returns how many squares are occupied in the chessboard,
// within the given rank.
func CountInRank(cb Chessboard, rank int) int {
	occupied := 0
	if rank > 8 || rank < 1 {
		return occupied
	}
	for _, file := range cb {
		if file[rank-1] {
			occupied += 1
		}
	}
	return occupied
}

// CountAll should count how many squares are present in the chessboard.
func CountAll(cb Chessboard) int {
	squares := 0
	for _, file := range cb {
		squares += len(file)
	}
	return squares
}

// CountOccupied returns how many squares are occupied in the chessboard.
func CountOccupied(cb Chessboard) int {
	occupied := 0
	for _, file := range cb {
		for _, f := range file {
			if f {
				occupied += 1
			}
		}
	}
	return occupied
}
