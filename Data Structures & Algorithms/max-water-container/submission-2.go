func maxArea(heights []int) int {
	result := 0
	left, right := 0, len(heights)-1
	for left < right{
		result = max(result, min(heights[left], heights[right])*(right-left))
		switch{
			case heights[left] < heights[right]:
				left++
			case heights[left] > heights[right]:
				right--
			default:
				left++
				right--
		}
	}
	return result
}
