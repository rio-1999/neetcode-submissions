func isAnagram(s string, t string) bool {

	if len(s) != len(t) {
		return false
	}

	chars := make([]int, 26)

	for i, _ := range s {

		chars[s[i] - 'a']++
		chars[t[i] - 'a']--
	}

	for _, c := range chars {
		if c != 0{
			return false
		}
	}

	return true
}	
