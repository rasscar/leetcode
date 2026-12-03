func smallestStringWithSwaps(s string, pairs [][]int) string {
	var n, i, j, k, pos, px, py int
	n = len(s)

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

	var unite func(x int, y int)
	unite = func(x int, y int) {
		px = find(x)
		py = find(y)
		if px == py {
			return
		}
		if r[px] < r[py] {
			var temp int
			temp = px
			px = py
			py = temp
		}
		p[py] = px
		if r[px] == r[py] {
			r[px]++
		}
	}

	for i = 0; i < len(pairs); i++ {
		unite(pairs[i][0], pairs[i][1])
	}

	var chs [][]byte
	var idx [][]int
	chs = make([][]byte, n)
	idx = make([][]int, n)

	for i = 0; i < n; i++ {
		px = find(i)
		chs[px] = append(chs[px], s[i])
		idx[px] = append(idx[px], i)
	}

	var ans []byte
	ans = make([]byte, n)

	var cnt [26]int

	for i = 0; i < n; i++ {
		if len(chs[i]) > 0 {
			for j = 0; j < 26; j++ {
				cnt[j] = 0
			}
			for j = 0; j < len(chs[i]); j++ {
				cnt[chs[i][j]-'a']++
			}

			pos = 0
			for j = 0; j < 26; j++ {
				for k = 0; k < cnt[j]; k++ {
					ans[idx[i][pos]] = byte(j) + 'a'
					pos++
				}
			}
		}
	}

	return string(ans)
}
