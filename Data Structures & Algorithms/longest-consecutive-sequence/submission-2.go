func longestConsecutive(nums []int) int {

	if len(nums) == 1{
		return 1
	}

	set := make(map[int]struct{}, len(nums))

	res := 0

	for _, num := range nums {
		set[num] = struct{}{}
	}

	for k := range set {
		if _, ok := set[k-1]; ok {
			continue
		}

		sum := 1

		for {
			if _, ok := set[k + 1]; !ok {
				break
			}
			sum++
			k++
		}

		res = max(res, sum)
	}

	return res
}
