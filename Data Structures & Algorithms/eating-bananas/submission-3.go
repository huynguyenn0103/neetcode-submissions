import "slices"

func timeRequired(piles []int, rate int)int{
	time := 0
	for _, pile := range piles{
		if pile % rate == 0{
			time += pile/rate
		} else {
			time += pile/rate + 1
		}
	}
	return time
}

func minEatingSpeed(piles []int, h int) int {
	result := math.MaxInt
	minRate, maxRate := 1, slices.Max(piles[:])
	for minRate <= maxRate{
		rate := minRate + (maxRate - minRate)/2
		timeNeed := timeRequired(piles, rate)
		if timeNeed <= h {
			result = min(result, rate)
			maxRate = rate - 1
		} else {
			minRate = rate + 1
		}
	}
	return result
}
