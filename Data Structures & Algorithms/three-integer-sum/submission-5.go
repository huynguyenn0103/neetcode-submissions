import "slices"

func threeSum(nums []int) [][]int {
	slices.Sort(nums)
	result := make([][]int, 0)
	n := len(nums)
	for i := 0; i < n; i++ {
		if i > 0 && nums[i] == nums[i-1]{continue}
		target := -nums[i]
		left, right := i+1, n-1
		for left < right {
			sum := nums[left] + nums[right]
			switch {
				case sum > target || right < n-1 && nums[right] == nums[right+1]:
					right--
				case sum < target || left > i+1 && nums[left] == nums[left-1]:
					left++
				default:
					result = append(result, []int{nums[left], nums[right], nums[i]})
					left++
					right--
			}
		}
	}
	return result
}
