func trap(height []int) int {
	indices := make([]int, 0)
	result := 0
	for i, h := range height{
		if len(indices) > 0{
			targetHeight := min(height[indices[0]], h)
			for len(indices) > 0 && h >= height[indices[len(indices)-1]]{
				firstIdx := indices[len(indices)-1]
				indices = indices[:len(indices)-1]

				if len(indices) == 0 {break}
				secondIdx := indices[len(indices)-1]
				result += (targetHeight - height[firstIdx]) * (firstIdx - secondIdx)
			}
		}
		indices = append(indices, i)
	}
	return result
}
