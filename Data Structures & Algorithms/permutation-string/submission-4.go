func checkInclusion(s1, s2 string) bool {
	if len(s1) > len(s2) {
		return false
	}

	var need, window [26]int
	for i := range s1 {
		need[s1[i]-'a']++
	}

	for right := range s2 {
		// 1. Add the new letter.
		window[s2[right]-'a']++

		// 2. If the window is too long, remove the leftmost letter.
		if right >= len(s1) {
			window[s2[right-len(s1)]-'a']--
		}

		// 3. Same counts means the window is a permutation of s1.
		if window == need {
			return true
		}
	}
	return false
}