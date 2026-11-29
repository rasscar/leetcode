func friendRequests(n int, restrictions [][]int, requests [][]int) []bool {
	var i, j, u, v, pu, pv, x, y int
	var p, r []int
	
	p = make([]int, n)
	r = make([]int, n)

	for i = 0; i < n; i++ {
		p[i] = i
	}

	var find func(x int) int
	find = func(x int) int {
		for p[x] != x {
			p[x] = p[p[x]]
			x = p[x]
		}
		return x
	}

	var unite func(a int, b int)
	unite = func(a int, b int) {
		a = find(a)
		b = find(b)
		if a == b {
			return
		}
		if r[a] < r[b] {
			var temp int
			temp = a
			a = b
			b = temp
		}
		p[b] = a
		if r[a] == r[b] {
			r[a]++
		}
	}

	var ans []bool
	ans = make([]bool, 0, len(requests))
	var ok bool

	for i = 0; i < len(requests); i++ {
		u = requests[i][0]
		v = requests[i][1]
		pu = find(u)
		pv = find(v)

		if pu == pv {
			ans = append(ans, true)
			continue
		}

		ok = true
		for j = 0; j < len(restrictions); j++ {
			x = find(restrictions[j][0])
			y = find(restrictions[j][1])

			if (x == pu && y == pv) || (x == pv && y == pu) {
				ok = false
				break
			}
		}

		if ok {
			unite(u, v)
		}
		ans = append(ans, ok)
	}

	return ans
}
