func hasDuplicate(nums []int) bool {
    mapExisted := make(map[int]bool)
	for _, num := range nums {
		if mapExisted[num]{
			return true
		}
		mapExisted[num]=true
	}
	return false
}
