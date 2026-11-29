func minCost(nums []int) int64 {
    tm := nums
    n := len(tm)
    var ans int64
    ans = 1<<63 - 1
    i:=0
    for i<n{
        j:=i
        for j+1<n && (tm[j+1] == tm[i]){
            j++
        }
        if j >= 1 && i<=n-2{
            v:= int64(tm[i])
            pCst:= int64(i) * v
            sCst:= int64(n-j-1) * v
            tot := pCst + sCst
                if tot < ans {
                ans = tot
                }
        }
        i = j + 1
        }
    return ans
}
