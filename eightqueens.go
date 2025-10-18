package piscine

func EightQueens() {
	var board [8]int

	var solve func(int)
	solve = func(col int) {
		if col == 8 {
			var result [8]byte
			for i := 0; i < 8; i++ {
				result[i] = byte(board[i]) + '0'
			}
			PrintStr(string(result[:]))
			PrintStr("\n")
			return
		}
		for row := 1; row <= 8; row++ {
			if isSafe(board, col, row) {
				board[col] = row
				solve(col + 1)
			}
		}
	}

	solve(0)
}

func isSafe(board [8]int, col, row int) bool {
	for i := 0; i < col; i++ {
		if board[i] == row || board[i]-i == row-col || board[i]+i == row+col {
			return false
		}
	}
	return true
}
