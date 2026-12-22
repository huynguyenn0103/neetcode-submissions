func isAnagram(s string, t string) bool {
	lenS, lenT := len(s), len(t)
	if lenS != lenT {return false}
	charWithFreq := make(map[byte]int)
	for i := 0; i < lenS; i++ {
		charWithFreq[s[i]]++
	}
	for i := 0; i < lenT; i++{
		if charWithFreq[t[i]] == 0 {
			return false
		}
		charWithFreq[t[i]]--
	}
	return true
}
