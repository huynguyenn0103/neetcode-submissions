func longestConsecutive(nums []int) int {
	result := 0
	longestConsecutiveByNum := make(map[int]int)
	for _, num := range nums{
		longestConsecutiveByNum[num]=1
	}
	for num := range longestConsecutiveByNum{
		longest := 1
		initNum := num
		num++
		for longestConsecutiveByNum[num] >= 1{
			longest += longestConsecutiveByNum[num]
			delete(longestConsecutiveByNum, num)
			num++
		}
		result = max(result, longest)
		longestConsecutiveByNum[initNum]=longest
	}
	return result
}
