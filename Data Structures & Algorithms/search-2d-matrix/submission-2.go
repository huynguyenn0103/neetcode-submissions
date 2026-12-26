func idxToPoint(idx, cols int) []int{
	row := idx / cols
	col := idx - row *cols
	return []int{row, col}
}

func searchMatrix(matrix [][]int, target int) bool {
	m, n := len(matrix), len(matrix[0])
	left, right := 0, m*n - 1
	for left <= right{
		mid := left + (right-left)/2
		toPoint := idxToPoint(mid, n)
		row, col := toPoint[0], toPoint[1]
		if matrix[row][col] == target{
			return true
		} else if matrix[row][col] < target{
			left = mid + 1
		} else {
			right = mid - 1
		}
	}
	return false
}
