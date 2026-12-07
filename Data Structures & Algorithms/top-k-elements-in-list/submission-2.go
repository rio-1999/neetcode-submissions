func topKFrequent(nums []int, k int) []int {

	box := make(map[int]int)

	for _, num := range nums {
		box[num]++
	}

	sizes := make([][]int, len(nums)+ 1)

	
	for key, value := range box {
		sizes[value] = append(sizes[value], key)
	}


	res := make([]int, 0,  k)
	for i := len(sizes)-1; i > 0 && len(res) < k; i-- {

		for _, num := range sizes[i] {
			res = append(res, num)
			if len(res) == k {
				break
			}
		}
		
	}

	return res
}
