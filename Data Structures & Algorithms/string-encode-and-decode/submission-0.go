type Solution struct{}

func (s *Solution) Encode(strs []string) string {
	var encoded strings.Builder
	for _, str := range strs {
		encoded.WriteString(strconv.Itoa(len(str)))
		encoded.WriteByte('#')
		encoded.WriteString(str)
	}
	return encoded.String()
}

func (s *Solution) Decode(encoded string) []string {
	result := make([]string, 0)
	i := 0
	for i < len(encoded) {
		j := i
		for encoded[j] != '#' {
			j++
		}
		length, _ := strconv.Atoi(encoded[i:j])
		start := j + 1
		end := start + length
		result = append(result, encoded[start:end])
		i = end
	}
	return result
}