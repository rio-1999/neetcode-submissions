func isValidSudoku(board [][]byte) bool {

	row := make([]map[byte]bool, 9)
	col := make([]map[byte]bool, 9)
	squ := make([]map[byte]bool, 9)

	for i := range 9 {
		row[i] = make(map[byte]bool)
		col[i] = make(map[byte]bool)
		squ[i] = make(map[byte]bool)
	}


	for i:= 0; i < 9; i++ {
		for j := 0; j < 9; j++ {

			base := board[i][j]

			if base == '.' {
				continue
			}

			k := (i/3)* 3 + (j/3)

			if row[i][base] || col[j][base] || squ[k][base] {
				return false
			}

			row[i][base] = true
			col[j][base] = true
			squ[k][base] = true
		}
	}


	return true
}
