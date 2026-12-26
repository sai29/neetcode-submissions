func isSubsequence(s string, t string) bool {
	sIndex := 0

	for _, char := range t {
		if sIndex < len(s) && rune(s[sIndex]) == char {
			sIndex++
		}
	}
	return sIndex == len(s)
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