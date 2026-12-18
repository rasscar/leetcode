func minimumCost(nums []int, cost []int, k int) int64 {
	var n, i, l, r int
	var p, c, dp []int64
	var base, cand int64

	n = len(nums)
	p = make([]int64, n+1)
	c = make([]int64, n+1)
	dp = make([]int64, n+1)

	for i = 0; i < n; i++ {
		p[i+1] = p[i] + int64(nums[i])
		c[i+1] = c[i] + int64(cost[i])
		dp[i+1] = 1 << 60
	}

	for l = 0; l < n; l++ {
		base = dp[l] + int64(k)*(c[n]-c[l])
		for r = l + 1; r <= n; r++ {
			cand = base + p[r]*(c[r]-c[l])
			if cand < dp[r] {
				dp[r] = cand
			}
		}
	}

	return dp[n]
}
