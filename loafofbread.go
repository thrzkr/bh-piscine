package piscine

func LoafOfBread(str string) string {
	if str == "" {
		return "\n"
	}
	runes := []rune(str)
	allSpaces := true
	for _, r := range runes {
		if r != ' ' {
			allSpaces = false
			break
		}
	}
	if allSpaces {
		return "\n"
	}
	nonSpaceCount := 0
	for _, r := range runes {
		if r != ' ' {
			nonSpaceCount++
		}
	}
	if nonSpaceCount < 5 {
		return "Invalid Output\n"
	}
	var result []rune
	i := 0
	length := len(runes)
	for i < length {
		hasMoreChars := false
		for k := i; k < length; k++ {
			if runes[k] != ' ' {
				hasMoreChars = true
				break
			}
		}
		if !hasMoreChars {
			break
		}
		chunkSize := 0
		for chunkSize < 5 && i < length {
			if runes[i] == ' ' {
				i++
				continue
			}
			result = append(result, runes[i])
			i++
			chunkSize++
		}
		if i < length {
			i++
		}
		hasMoreChars = false
		for k := i; k < length; k++ {
			if runes[k] != ' ' {
				hasMoreChars = true
				break
			}
		}
		if hasMoreChars {
			result = append(result, ' ')
		}
	}
	result = append(result, '\n')
	return string(result)
}
