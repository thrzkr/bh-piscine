package piscine

func LoafOfBread(str string) string {
	var runes []rune
	for _, r := range str {
		if r != ' ' {
			runes = append(runes, r)
		}
	}
	if len(runes) < 5 {
		return "Invalid Output\n"
	}
	var result []rune
	length := len(runes)
	i := 0
	for i < length {
		chunkSize := 0
		for chunkSize < 5 && i < length {
			result = append(result, runes[i])
			i++
			chunkSize++
		}
		if i >= length {
			break
		}
		i++
		if i < length {
			result = append(result, ' ')
		}
	}
	result = append(result, '\n')
	return string(result)
}
