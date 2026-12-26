func isSubsequence(s string, t string) bool {
	sMap := map[int]rune{}
	sCount, tCount := 0, 0
	
	for i, char := range s {
		sMap[i] = char
		sCount++
	}

	for ch, count := range sMap {
		fmt.Printf("%c: %d\n", ch, count)
	}

	for _, char := range t {
		if sMap[tCount] == char {
			tCount++
		}

	}

	if tCount == sCount {
		return true
	}


	return false


}
