func hasDuplicate(nums []int) bool  {

	seen := make(map[int]struct{})

	for _, num := range nums {
		seen[num] = struct{}{}
	}

	if len(seen) < len(nums) {
		return true
	}

	return false
}
