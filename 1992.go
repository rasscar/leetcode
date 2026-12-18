func findFarmland(land [][]int) [][]int {
	rows, cols := len(land), len(land[0])
	var groups [][]int

	for r := 0; r < rows; r++ {
		row := land[r]
		for c := 0; c < cols; c++ {
			if row[c] == 0 {
				continue
			}
			if c > 0 && row[c-1] == 1 {
				continue
			}
			if r > 0 && land[r-1][c] == 1 {
				continue
			}

			bottom := r
			for bottom+1 < rows && land[bottom+1][c] == 1 {
				bottom++
			}

			bottomRow := land[bottom]
			right := c
			for right+1 < cols && bottomRow[right+1] == 1 {
				right++
			}

			groups = append(groups, []int{r, c, bottom, right})
		}
	}

	return groups
}
