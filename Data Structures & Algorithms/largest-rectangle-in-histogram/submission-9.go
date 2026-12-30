func largestRectangleArea(heights []int) int {
	stack := make([]int, 0)
	result := 0
	n := len(heights)

	for i := 0; i <=n; i++ {
		for len(stack) > 0 && (i==n || heights[i] < heights[stack[len(stack)-1]]){
			topIdx := stack[len(stack)-1]
			stack = stack[:len(stack)-1]

			areaToRight := (i-1-topIdx) * heights[topIdx]
			areaAtIdx := heights[topIdx]
			areaToLeft := 0
			if len(stack) > 0 {
				areaToLeft = (topIdx-1-stack[len(stack)-1]) * heights[topIdx]
			} else {
				areaToLeft = (topIdx) * heights[topIdx]
			}
			result = max(result, areaToRight + areaAtIdx + areaToLeft)
		}
		stack = append(stack, i)
	}
	return result
}
