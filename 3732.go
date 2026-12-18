func maxProduct(nums []int) int64 {
    var f, s int64
    for _, x:= range nums{
        v := int64(x)
        if v < 0 {
            v = -v
        }
        if v > f{
            s = f
            f = v
        }else if v > s{
            s = v
        }
    }
    return f * s * 100000
}
