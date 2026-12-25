func topKFrequent(nums []int, k int) []int {


	counts := make(map[int]int)

	for _, num := range nums {
		counts[num]++
	}

	order := make([][]int, len(nums) + 1)

	for num, sum := range counts {
		order[sum] = append(order[sum], num)
	}

	res := make([]int, 0, k)
	for i := len(order) - 1; len(res) < k; i-- {
		if len(order[i]) == 0 {
			continue
		}

		for _, num := range order[i] {
			res = append(res, num)
		}
	}


	return res[:k]


}