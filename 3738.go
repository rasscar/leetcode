func longestSubarray(nums []int) int {
	n := len(nums)
	ans, pre := 1, 0
	l := 0
	for l < n {
		r := l
		for r+1 < n && nums[r] <= nums[r+1] {
			r++
		}
		length := r - l + 1
		if m := length + 1; m < n {
			if m > ans {
				ans = m
			}
		} else {
			if n > ans {
				ans = n
			}
		}
		if l > 0 && (pre == 1 || length == 1 || nums[l-2] <= nums[l] || nums[l-1] <= nums[l+1]) {
			if pre+length > ans {
				ans = pre + length
			}
		}
		pre = length
		l = r + 1
	}
	return ans
}
