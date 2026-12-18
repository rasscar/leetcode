package main

func max(a,b int) int {
	if a>b {
		return a
	}
	return b
}

func longestArithmetic(v []int) int {
	n := len(v)

	dpl := make([]int,n)
	dpr := make([]int,n)

	for i:=0;i<n;i++{
		dpl[i] = 2
		dpr[i] = 2
	}

	ans := 2
	dpl[0] = 1

	for i:=2;i<n;i++{
		if v[i]-v[i-1] == v[i-1]-v[i-2] {
			dpl[i] = dpl[i-1] + 1
		}else{
			dpl[i] = 2
		}
	}

	dpr[n-1] = 1

	for i:=n-3;i>=0;i--{
		if v[i+1]-v[i] == v[i+2]-v[i+1] {
			dpr[i] = dpr[i+1] + 1
		}else{
			dpr[i] = 2
		}
	}

	for i:=0;i<n;i++{

		if i>0 {
			ans = max(ans , dpl[i-1] + 1)
		}

		if i+1<n {
			ans = max(ans , dpr[i+1] + 1)
		}

		if i>0 && i+1<n {

			diff := v[i+1] - v[i-1]

			if diff%2 != 0 {
				continue
			}

			length := 1

			if i-2>=0 && v[i-1]-v[i-2] == diff/2 {
				length += dpl[i-1]
			}else{
				length += 1
			}

			if i+2<n && v[i+2]-v[i+1] == diff/2 {
				length += dpr[i+1]
			}else{
				length += 1
			}

			ans = max(ans , length)
		}
	}

	return ans
}
