func arrayChange(nums []int, operations [][]int) []int {
    final := map[int]int{}
    for _, op := range slices.Backward(operations) {
        end, ok := final[op[1]]
        if !ok {
            end = op[1]
        }
        final[op[0]] = end
    }
    for i, x := range nums {
        if end, ok := final[x]; ok {
            nums[i] = end
        }
    }
    return nums
}
