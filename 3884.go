func sortItems(n int, m int, group []int, beforeItems [][]int) []int {
	var i, j, g, u int

	for i = 0; i < n; i++ {
		if group[i] < 0 {
			group[i] = m + i
		}
	}

	var befG [][]int
	befG = make([][]int, m+n)

	for i = 0; i < n; i++ {
		g = group[i]
		for j = 0; j < len(beforeItems[i]); j++ {
			u = beforeItems[i][j]
			if group[u] != g {
				befG[g] = append(befG[g], group[u])
			}
		}
	}

	var it, grp []int
	it = toposort(beforeItems)
	grp = toposort(befG)

	if it == nil || grp == nil {
		return []int{}
	}

	var rk []int
	rk = make([]int, m+n)
	for i = 0; i < len(grp); i++ {
		rk[grp[i]] = i
	}

	urutStabil(it, group, rk, 0, n-1)

	return it
}

func toposort(bef [][]int) []int {
	var n, i, j, k, u, v int
	n = len(bef)

	var aft [][]int
	var nd, rd []int

	aft = make([][]int, n)
	nd = make([]int, n)
	rd = make([]int, 0)

	for i = 0; i < n; i++ {
		nd[i] = len(bef[i])
		for j = 0; j < len(bef[i]); j++ {
			u = bef[i][j]
			aft[u] = append(aft[u], i)
		}
		if nd[i] == 0 {
			rd = append(rd, i)
		}
	}

	for k = 0; k < len(rd); k++ {
		u = rd[k]
		for j = 0; j < len(aft[u]); j++ {
			v = aft[u][j]
			nd[v]--
			if nd[v] == 0 {
				rd = append(rd, v)
			}
		}
	}

	if len(rd) < n {
		return nil
	}
	return rd
}

func urutStabil(ar []int, g []int, rk []int, kiri int, kanan int) {
	if kiri >= kanan {
		return
	}

	var mid int
	mid = (kiri + kanan) / 2
	urutStabil(ar, g, rk, kiri, mid)
	urutStabil(ar, g, rk, mid+1, kanan)

	var temp []int
	temp = make([]int, kanan-kiri+1)
	var i, j, k int
	i = kiri
	j = mid + 1
	k = 0

	for i <= mid && j <= kanan {
		if rk[g[ar[i]]] <= rk[g[ar[j]]] {
			temp[k] = ar[i]
			i++
		} else {
			temp[k] = ar[j]
			j++
		}
		k++
	}
	for i <= mid {
		temp[k] = ar[i]
		i++
		k++
	}
	for j <= kanan {
		temp[k] = ar[j]
		j++
		k++
	}
	for i = 0; i < len(temp); i++ {
		ar[kiri+i] = temp[i]
	}
}
]
