type Solution struct{}

func (s *Solution) Encode(strs []string) string {
	var sb strings.Builder
	for _, s := range strs {
		sb.WriteString(strconv.Itoa(len(s)))
		sb.WriteByte('#')
		sb.WriteString(s)
	}
	return sb.String()
}

func (s *Solution) Decode(encoded string) []string {
	result := []string{}
	for len(encoded) > 0 {
		sep := strings.IndexByte(encoded, '#')
		length, _ := strconv.Atoi(encoded[:sep])

		start := sep + 1
		end := start + length
		result = append(result, encoded[start:end])
		encoded = encoded[end:]
	}
	return result
}
