func isAnagram(s string, t string) bool {

	if (len(s) !=  len(t) ){
		return false
	}

	var buf [26]int

	for i := 0; i < len(s); i++ {
		buf[s[i]-'a']++
		buf[t[i]-'a']--
	}

	for _, c := range buf {
		if c != 0 {
			return false
		}
	}

	return true
}
