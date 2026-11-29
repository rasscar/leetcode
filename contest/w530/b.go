func countValidStrings(n int, k int) int {
    var mod int
    mod = 1000000007

    var mPow func(b int, ex int) int
    mPow = func(b int, ex int)int{
        var ress int
        ress = 1
        b = b%mod
        for ex > 0{
            if ex&1 ==1{
                ress = (ress*b)%mod
            }
            b = (b*b)%mod
        ex >>=1
        }
    return ress
    }
    if k>=n{
        return mPow(26,n)
    }
    var ans int
    ans = (mPow(26,k)*mPow(25,n-k))%mod
    return ans
    
}
