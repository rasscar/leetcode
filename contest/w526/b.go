func minimumMaxValue(n int, index int, value int) int64 {
    var p, d,v int64
    v = int64(value)
    if value == 1 {
        return -1
    }
    p = v
    if v% 2 == 0{
        p = 2
    }else{
        d = 3 
        for true{
            if d*d > v {
            break
        }
        if v%d == 0 {
            p = d
            break
        }
        d += 2
        }
    }
    if index > 0 {
      if v < p+2*int64(index)-1 {
        return -1
      }
    }

    if index == n-1 {
    return v
    }
  return v + p + 2*int64(n-2-index)
}
