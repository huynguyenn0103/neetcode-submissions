func dailyTemperatures(temperatures []int) []int {
	stack := make([]int, 0)
	result := make([]int, len(temperatures))
	for i, temp := range temperatures{
		for len(stack) > 0 && temp > temperatures[stack[len(stack)-1]]{
			targetIdx := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			result[targetIdx] = i - targetIdx
		}
		stack = append(stack, i)
	}
	return result
}
