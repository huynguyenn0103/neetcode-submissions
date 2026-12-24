func maxProfit(prices []int) int {
	result := 0
	n := len(prices)
	if n <= 1 {
		return result
	}
	left, right := 0, 1
	for right < n {
		if prices[right] <= prices[left]{
			left = right
		}
		result = max(result, prices[right]-prices[left])
		right++
	}
	return result
}
