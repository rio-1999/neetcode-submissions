func search(nums []int, target int) int {

	l, r  := 0, len(nums) - 1

	for l <= r {
		middle := (r - l) / 2 + l
		if nums[middle] == target  {
			return middle
		} else if nums[middle] < target {
			l = middle + 1
		} else {
			r = middle - 1
		}
	}

	return -1
}
