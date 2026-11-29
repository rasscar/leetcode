func findMismatchedSegments(s1 string, s2 string) [][]string {
    	ress := [][]string{}
	x := len(s1)
	for i := 0; i < x; i++ {
		if s1[i] != s2[i] {
			s := i
			for i < x && s1[i] != s2[i] {
				i++
			}
			ress = append(ress, []string{s1[s:i], s2[s:i]})
		}
	}
	return ress

}
