func threeSum(nums []int) [][]int {


	var res [][]int

	sort.Ints(nums)

	for i := 0; i < len(nums); i++ {

		base := nums[i]

		if base > 0 {
			break
		}

		if i > 0 && base == nums[i - 1] {
			continue
		}

		left, right := i + 1 , len(nums) - 1

		for left < right {
			threeSum := base + nums[left] + nums[right]

			if threeSum > 0 {
				right--
			} else if threeSum < 0 {
				left++
			} else {
				res = append(res, []int{base, nums[left], nums[right]})
				left++
				right--

				for left < right && nums[left] == nums[left - 1] {
					left++
				}
			}
		}

	}

	return res
}
