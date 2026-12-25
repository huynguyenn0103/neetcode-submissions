func lengthOfLongestSubstring(s string) int {
	charSet := make(map[byte]bool)
	result := 0
	left, right := 0, 0
	n := len(s)
	for right < n {
		if charSet[s[right]]{
			result = max(result, right - left)
			for charSet[s[right]]{
				charSet[s[left]] = false
				left++
			}
		}
		charSet[s[right]]=true
		right++
	}
	return max(result, n-left)
}
