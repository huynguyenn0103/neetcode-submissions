func isPresent(freqByChar map[byte]int)bool{
	for _, freq := range freqByChar{
		if freq > 0 {return false}
	}
	return true
}

func minWindow(s string, t string) string {
	result := s
	existed := false
    // When consist of t, move left from left+1 to letter existed in both string
	freqByChar := make(map[byte]int)
	for i := 0; i < len(t); i++{
		c := t[i]
		freqByChar[c]++
	}
	left := 0
	for right := 0; right < len(s); right++{
		c := s[right]
		freqByChar[c]--
		if isPresent(freqByChar){
			existed = true
			for isPresent(freqByChar){
				if right - left + 1 < len(result){
					result = s[left:right+1]
				}
				freqByChar[s[left]]++
				left++
			}
		}	
	}
	if existed {
		return result
	}
	return ""
}
