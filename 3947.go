func urut(ar [][]int, kiri int, kanan int) {
	if kiri >= kanan {
		return
	}
	var mid int
	mid = (kiri + kanan) / 2
	urut(ar, kiri, mid)
	urut(ar, mid+1, kanan)

	var temp [][]int
	temp = make([][]int, kanan-kiri+1)
	var i, j, k int
	i = kiri
	j = mid + 1
	k = 0

	for i <= mid && j <= kanan {
		if ar[i][0] <= ar[j][0] {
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

func maximumSaleItems(items [][]int, budget int) int {
	var n, i, f, m int
	n = len(items)

	var cheapest int64
	cheapest = int64(items[0][1])
	for i = 0; i < n; i++ {
		if int64(items[i][1]) < cheapest {
			cheapest = int64(items[i][1])
		}
	}

	var fCount []int
	fCount = make([]int, n+1)
	for i = 0; i < n; i++ {
		fCount[items[i][0]]++
	}

	var mCount []int
	mCount = make([]int, n+1)
	for f = 1; f <= n; f++ {
		for m = f; m <= n; m += f {
			mCount[f] += fCount[m]
		}
	}

	var slots [][]int
	slots = make([][]int, 0)

	for i = 0; i < n; i++ {
		var price, free int64
		price = int64(items[i][1])
		if price >= 2*cheapest {
			continue
		}

		free = int64(mCount[items[i][0]] - 1)
		if free > 0 {
			var tmp []int
			tmp = make([]int, 2)
			tmp[0] = int(price)
			tmp[1] = int(free)
			slots = append(slots, tmp)
		}
	}

	urut(slots, 0, len(slots)-1)

	var rem, dbl int64
	rem = int64(budget)
	dbl = 0

	for i = 0; i < len(slots); i++ {
		var price, avail, take int64
		price = int64(slots[i][0])
		avail = int64(slots[i][1])

		take = avail
		if rem/price < take {
			take = rem / price
		}

		dbl += take
		rem -= take * price

		if rem < price {
			break
		}
	}

	return int(2*dbl + rem/cheapest)
}
