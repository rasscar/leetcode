func resultingString(s string) string {
	var n, i, x, y int
	n = len(s)

	var ans []byte
	ans = make([]byte, 0)

	for i = 0; i < n; i++ {
		if len(ans) == 0 {
			ans = append(ans, s[i])
		} else {
			x = int(ans[len(ans)-1] - 'a')
			y = int(s[i] - 'a')

			if (x+1)%26 == y || (y+1)%26 == x {
				ans = ans[:len(ans)-1]
			} else {
				ans = append(ans, s[i])
			}
		}
	}

	return string(ans)
}
