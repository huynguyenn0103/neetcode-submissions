func characterReplacement(s string, k int) int {
	result := 0
	for target := byte('A'); target <= 'Z'; target++{
		remain := k
		left := 0
		for right := 0; right < len(s); right++ {
			if s[right] != target{
				if remain == 0 {
					for s[left] == target{
						left++
					}
					left++
					remain++
				}
				remain--
			}
			result = max(result, right - left + 1)
		}
	} 
	return result
}
