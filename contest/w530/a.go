func findMirrorException(nums []int) int {
    var n int
    n = len(nums)
    var a map[int]bool
    a = make(map[int]bool)
    for i:=0; i<n; i++{
        a[nums[i]] = true
    }
    var x, b, c int
    for x = range a{
        b = 0
        c = x
        for c !=0{
            b = b*10+c%10
            c /=10
        }
        if !a[b]{
            return x
        }
    }
    return -1 
}
