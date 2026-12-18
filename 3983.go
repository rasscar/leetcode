func canMakeSubsequence(s string, t string) bool {
    n, m := len(s), len(t)
    if n > m {
        return false
    }
    if n == 1 {
        return true
    }

    pref := make([]int, 1, n+1)
    pref[0] = -1
    j, fail := 0, n
    for i := 0; i < n; i++ {
        for j < m && t[j] != s[i] {
            j++
        }
        if j == m {
            fail = i
            break
        }
        pref = append(pref, j)
        j++
    }
    if fail == n {
        return true
    }

    r := m
    for i := n - 1; i > fail; i-- {
        r--
        for r >= 0 && t[r] != s[i] {
            r--
        }
        if r <= 0 {
            return false
        }
    }
    if pref[fail]+1 < r {
        return true
    }
    for k := fail - 1; k >= 0; k-- {
        r--
        for r >= 0 && t[r] != s[k+1] {
            r--
        }
        if r <= 0 {
            return false
        }
        if pref[k]+1 < r {
            return true
        }
    }
    return false
}
