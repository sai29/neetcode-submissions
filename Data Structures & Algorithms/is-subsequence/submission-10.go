func isSubsequence(s string, t string) bool {
	sMap := map[int]rune{}
	tCount := 0
	
	for i, char := range s {
		sMap[i] = char
	}

	for _, char := range t {
		if sMap[tCount] == char {
			tCount++
		}

	}
	return tCount == len(s)
}


// func isSubsequence(s string, t string) bool {
// 	sIndex := 0

// 	for i := 0; i < len(t); i++ {
// 		if sIndex < len(s) && s[sIndex] == t[i] {
// 			sIndex++
// 		}
// 	}

// 	return sIndex == len(s)
// }