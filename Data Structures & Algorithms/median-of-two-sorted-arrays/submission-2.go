func findMedianSortedArrays(nums1 []int, nums2 []int) float64 {
	if len(nums1) > len(nums2){
		nums1, nums2 = nums2, nums1
	}
	n1, n2 := len(nums1), len(nums2)
	total := (n1 + n2)/2
	
	left, right := 0, n1
	for left <= right {
		mid := left + (right - left)/2

		maxLeft1, minRight1 := -math.MaxInt, math.MaxInt
		maxLeft2, minRight2 := -math.MaxInt, math.MaxInt

		if mid < n1 {
			minRight1 = nums1[mid]
		}
		if mid > 0 {
			maxLeft1 = nums1[mid-1]
		}

		if total - mid < n2{
			minRight2 = nums2[total-mid]
		}
		if total - mid > 0 {
			maxLeft2 = nums2[total-mid-1]
		}

		if maxLeft1 <= minRight2 && maxLeft2 <= minRight1{
			if (n1+n2) % 2 == 0 {
				return float64(max(maxLeft1, maxLeft2) + min(minRight1,minRight2))/2
			} else {
				return float64(min(minRight1, minRight2))
			}
		} else if maxLeft1 > minRight2{
			right = mid - 1
		} else {
			left = mid + 1
		}
	}
	return 1.0
}
