func groupAnagrams(strs []string) [][]string {

	seen := make(map[[26]byte][]string)


	for _, str := range strs {
		var key [26]byte

		for _, c := range str {
			key[c - 'a']++
		}

		seen[key] = append(seen[key], str)
	}


    res := make([][]string, 0, len(seen))
	for _, v := range seen {
		res = append(res, v)
	}


	return res
}
