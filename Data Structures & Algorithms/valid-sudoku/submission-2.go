func checkRow(row int, board [][]byte)bool {
	var seen [9]bool
	for col := 0; col < 9; col++{
		c := board[row][col]
		if c == '.'{continue}
		if seen[c - '1'] {return false}
		seen[c - '1'] = true
	}
	return true
}

func checkCol(col int, board [][]byte)bool{
	var seen [9]bool
	for row := 0; row < 9; row++ {
		c := board[row][col]
		if c == '.'{continue}
		if seen[c - '1'] {return false}
		seen[c - '1'] = true
	}
	return true
}

func check3x3(startRow, startCol int, board [][]byte)bool{
	var seen [9]bool
	for row := startRow; row < startRow + 3; row++{
		for col := startCol; col < startCol + 3; col++{
			c := board[row][col]
			if c == '.'{continue}
			if seen[c - '1'] {return false}
			seen[c - '1'] = true
		}
	}
	return true
}

func isValidSudoku(board [][]byte) bool {
	for i := 0; i < 9; i++ {
		if !checkRow(i, board) || !checkCol(i, board) {return false}
	}
	for row := 0; row < 9; row += 3 {
		for col := 0; col < 9; col += 3{
			if !check3x3(row,col,board){
				return false
			}
		}
	}
	return true
}
