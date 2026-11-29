func maxRevenue(positions []int, revenue []int, gap int, boost int) int64 {
      var n, pr, l, r, nx int
    n = len(positions)

    var pf,sf []int64
    pf = make([]int64, n+1)
    sf = make([]int64, n+1)
    for i := 0; i<n; i++{
        pr = cari(positions, positions[i]-gap+1)
        var t int64
        t = int64(revenue[i])+pf[pr]
        if t>pf[i]{
            pf[i+1] = t
        }else{
            pf[i+1] = pf[i]
        }
    }
    for i:= n-1; i>= 0;i--{
        nx = cari(positions, positions[i]+gap)
        var t int64
        t = int64(revenue[i]) + sf[nx]

        if t>sf[i+1]{
            sf[i] =t
        }else{
            sf[i] = sf[i+1]
        }
    }
    var ress int64
    ress = pf[n]
    for i:=0; i<n;i++{
        l = cari(positions, positions[i]-2*gap+1)
		r = cari(positions, positions[i]+2*gap)

        var c int64
        c = int64(boost)*int64(revenue[i]) +pf[l] + sf[r]
        if c > ress{
            ress = c
        }
    }
    return ress
}
func cari(ar []int, t int)int{
        var l,r,m int
        l = 0
        r = len(ar)
        for l<r{
            m = l + (r-l)/2
            if ar[m] < t{
                l = m+1
            }else{
                r = m
            }
        }
    return l
    }
