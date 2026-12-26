func hasDuplicate(nums []int) bool {
	freqMap := make(map[int]int)
	for _, v := range nums {
		if _, ok := freqMap[v]; ok {
			return true
		} else {
			freqMap[v]++
		}
	}
	return false
    
}
