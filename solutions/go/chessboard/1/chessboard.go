package chessboard

type File []bool

type Chessboard map[string]File

func CountInFile(cb Chessboard, file string) int {
    f, exists := cb[file]
    if !exists {
        return 0
    }

    count := 0
    for _, occupied :=range f {
        if occupied {
            count ++
        }
    }
    return count
}


// CountInRank returns how many squares are occupied in the chessboard,
// within the given rank.
func CountInRank(cb Chessboard, rank int) int {
	if rank < 1 || rank > 8 {
        return 0
    }

    count := 0
    for _, file := range cb {
        if rank-1 < len(file) && file[rank-1] {
            count ++
        }
    }
    	return count
}

// CountAll should count how many squares are present in the chessboard.
func CountAll(cb Chessboard) int {
	total := 0
    for range cb {
        for range cb["A"] {
            total ++
        }
    }
    return total 
}

// CountOccupied returns how many squares are occupied in the chessboard.
func CountOccupied(cb Chessboard) int {
	totalOccupied := 0
    for fileKey := range cb {
        totalOccupied += CountInFile(cb, fileKey)
    }
    	return totalOccupied 
}
