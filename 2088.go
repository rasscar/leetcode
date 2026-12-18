var buf [50000]int

func solve(grid [][]int, start, end, delta int) (count int) {
	m := len(grid[0])
	dp, prev := buf[:m], 0
	copy(dp, grid[start-delta])
	for i := start; i != end; i += delta {
		dp[0], prev = grid[i][0], dp[0]
		for j := 1; j < m-1; j++ {
			active := min(1, dp[j]) * (min(prev, dp[j+1]) + 1)
			dp[j], prev = grid[i][j]*max(active, 1), dp[j]
			count += max(0, dp[j]-1)
		}
		dp[m-1] = grid[i][m-1]
	}
	return count
}

func countPyramids(grid [][]int) int {
	if len(grid) < 2 || len(grid[0]) < 3 {
		return 0
	}
	return solve(grid, 1, len(grid), 1) + solve(grid, len(grid)-2, -1, -1)
}
