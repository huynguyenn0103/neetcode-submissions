func productExceptSelf(nums []int) []int {
	productPrefixes := make([]int, 0)
	productSuffixes := make([]int, 0)
	curProdPrefix, curProdSuffix := 1, 1
	n := len(nums)
	for i := 0; i < n; i++ {
		productPrefixes = append(productPrefixes, curProdPrefix)
		productSuffixes = append(productSuffixes, curProdSuffix)
		curProdPrefix *= nums[i]
		curProdSuffix *= nums[n-1-i]
	}
	result := make([]int, 0, n)
	for i := 0; i < n; i++ {
		result = append(result,  productPrefixes[i] * productSuffixes[n-1-i])
	}
	return result
}
