func groupAnagrams(strs []string) [][]string {

	seen := make(map[[26]int][]string)

	for _, str := range strs {
		var counts [26]int

		for _, c := range str {
			counts[c - 'a']++
		}

		seen[counts] = append(seen[counts], str)

	}

	ans := make([][]string, 0, len(seen))

	for _, v := range seen {
		ans = append(ans, v)
	}

	return ans

}
