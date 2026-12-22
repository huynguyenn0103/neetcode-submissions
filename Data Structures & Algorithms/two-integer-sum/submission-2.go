func twoSum(nums []int, target int) []int {
    seenToIdx := make(map[int]int)
	for i, num := range nums{
		if seenIdx, existed := seenToIdx[target - num]; existed {
			return []int{seenIdx, i}
		}
		seenToIdx[num]= i
	}
	return []int{}
}
