func twoSum(numbers []int, target int) []int {
	left := 0
	right := len(numbers) - 1
	for left < right {
		total := numbers[left] + numbers[right]
		if total < target {
			left++
		} else if total > target {
			right--
		} else {
			return []int{left + 1, right + 1}
		}
	}

	return []int{-1, -1}
}
