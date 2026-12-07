func minimumBuckets(hamsters string) int {
	var n, i, b int
	n = len(hamsters)
	b = 0

	for i = 0; i < n; i++ {
		if hamsters[i] != 'H' {
			continue
		}

		if i+1 < n && hamsters[i+1] == '.' {
			b++
			i += 2
		} else if i > 0 && hamsters[i-1] == '.' {
			b++
		} else {
			return -1
		}
	}

	return b
}
