func validArrangement(pairs [][]int) [][]int {
	var g map[int][]int
	var deg map[int]int
	var pth, st []int
	var res [][]int
	var i, j, u, v, start, node, d int
	var p, tmp []int

	g = make(map[int][]int)
	deg = make(map[int]int)

	for i = 0; i < len(pairs); i++ {
		p = pairs[i]
		g[p[0]] = append(g[p[0]], p[1])
		deg[p[0]]++
		deg[p[1]]--
	}

	start = pairs[0][0]
	for node, d = range deg {
		if d == 1 {
			start = node
			break
		}
	}

	pth = make([]int, 0)
	st = make([]int, 0)
	st = append(st, start)

	for len(st) > 0 {
		u = st[len(st)-1]
		if len(g[u]) > 0 {
			v = g[u][len(g[u])-1]
			g[u] = g[u][:len(g[u])-1]
			st = append(st, v)
		} else {
			pth = append(pth, u)
			st = st[:len(st)-1]
		}
	}

	for i, j = 0, len(pth)-1; i < j; i, j = i+1, j-1 {
		var temp int
		temp = pth[i]
		pth[i] = pth[j]
		pth[j] = temp
	}

	res = make([][]int, 0, len(pth)-1)
	for i = 0; i+1 < len(pth); i++ {
		tmp = make([]int, 2)
		tmp[0] = pth[i]
		tmp[1] = pth[i+1]
		res = append(res, tmp)
	}

	return res
}
