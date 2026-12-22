// O(N)

func groupKey(str string) [26]int{
	var counts [26]int
	for i := 0; i < len(str);i++{
		counts[str[i]-'a']++
	}
	return counts
}

func groupAnagrams(strs []string) [][]string {
	groupByAnagram := make(map[[26]int][]string)
	for _, str := range strs{
		key := groupKey(str)
		groupByAnagram[key] = append(groupByAnagram[key], str)
	}
	result := make([][]string, 0)
	for _, group := range groupByAnagram{
		result = append(result, group)
	}
	return result
}
