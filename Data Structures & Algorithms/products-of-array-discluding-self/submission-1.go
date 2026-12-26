func productExceptSelf(nums []int) []int {

	l, r := make([]int, 0, len(nums)), make([]int, 0, len(nums))

	for i := 0; i < len(nums); i++ {

		ri := len(nums) - 1 - i
		if i == 0 {
			l = append(l, nums[i])
			r = append(r, nums[ri])
			continue
		}


		preL := l[i - 1]
		preR := r[i - 1]

		l = append(l, preL * nums[i])
		r = append(r, preR * nums[ri])
	}

	res := make([]int, 0, len(nums))
	for i := 0; i < len(nums); i++ {
		li, ri := i - 1, len(r) - 1 - 1 - i

		if li < 0 {
			res = append(res, r[ri])
		} else if ri < 0 {
			res = append(res, l[li])
		} else {
			res = append(res, r[ri] * l[li])
		}
	}

	return res
}
