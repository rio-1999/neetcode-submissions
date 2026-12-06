func isAnagram(s string, t string) bool {

	if len(s) != len(t) {
		return false
	}

	seen := make([]int, 26)

	for i := 0; i < len(s); i++ {
		charS := s[i] - 'a'
		charT := t[i] - 'a'

		seen[charS] += 1
		seen[charT] -= 1
	}

	for _, v := range seen {
		if v != 0 {
			return false
		}
	}

	return true
}	
