func isValid (c byte)bool {
	return (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9')
}

func lowercase (c byte) byte {
	if (c >= 'A' && c <= 'Z'){
		return 'a' + (c - 'A')
	}
	return c
}

func isPalindrome(s string) bool {
	n := len(s)
	left, right := 0, n-1
	for left <= right {
		for left < n && !isValid(s[left]){
			left++
		}
		for right >= 0 && !isValid(s[right]){
			right--
		}
		if left < n && right >= 0 && lowercase(s[left]) != lowercase(s[right]){
			return false
		}
		left++
		right--
	}
	return true
}
