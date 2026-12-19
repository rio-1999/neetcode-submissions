func isAnagram(s string, t string) bool {

	if len(s) != len(t) {
		return false
	}

	chars := make([]int, 26)

	for i := 0; i < len(s); i++ {
		chars[s[i] - 'a']++
		chars[t[i] - 'a']--
	}

	for _, char := range chars {
		if char != 0 {
			return false
		}
	}

	return true
}	
