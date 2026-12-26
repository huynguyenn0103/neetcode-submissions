func findMin(nums []int) int {
	n := len(nums)
	result := math.MaxInt
	left, right := 0, n-1
	for left <= right {
		mid := left + (right-left)/2
		result = min(result, nums[mid])
		if nums[mid] >= nums[left] && nums[mid] >= nums[right]{
			left = mid + 1
		} else {
			right = mid - 1
		}
	}
	return result
}
