func nthUglyNumber(n int, a int, b int, c int) int {
	var A, B, C, ab, ac, bc, abc, l, r, m, jum int64

	A = int64(a)
	B = int64(b)
	C = int64(c)

	var gcd func(x int64, y int64) int64
	gcd = func(x int64, y int64) int64 {
		for y != 0 {
			x, y = y, x%y
		}
		return x
	}

	var lcm func(x int64, y int64) int64
	lcm = func(x int64, y int64) int64 {
		return x / gcd(x, y) * y
	}

	ab = lcm(A, B)
	ac = lcm(A, C)
	bc = lcm(B, C)
	abc = lcm(ab, C)

	l = 1
	r = 2000000000

	for l < r {
		m = l + (r-l)/2
		jum = m/A + m/B + m/C - m/ab - m/ac - m/bc + m/abc
		
		if jum >= int64(n) {
			r = m
		} else {
			l = m + 1
		}
	}

	return int(l)
}
