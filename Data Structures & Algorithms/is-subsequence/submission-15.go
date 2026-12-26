func isSubsequence(s string, t string) bool {
	tCount := 0

	if s == "" {
		return true
	}


	for _, char := range t {
		if tCount < len(s) && rune(s[tCount]) == char {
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