func twoSum(nums []int, target int) []int {

	seen := make(map[int]int)

	for i, v := range nums {

		comp := target - v

		if idx, ok := seen[comp]; ok {
			return []int{idx, i}
		}

		seen[v] = i 
	}

	return nil
    
}
