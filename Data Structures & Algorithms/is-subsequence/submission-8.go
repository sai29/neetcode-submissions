func isSubsequence(s string, t string) bool {
	sMap := map[int]rune{}
	sCount, tCount := 0, 0
	
	for i, char := range s {
		sMap[i] = char
		sCount++
	}

	for _, char := range t {
		if sMap[tCount] == char {
			tCount++
		}

	}
	return tCount == sCount
}
