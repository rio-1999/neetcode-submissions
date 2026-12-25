func twoSum(nums []int, target int) []int {

	seen := make(map[int]int)

	for idx, num := range nums {
		if i, ok := seen[target - num]; ok {
			return []int{i, idx}
		}

		seen[num] = idx
	}

	return nil
}
