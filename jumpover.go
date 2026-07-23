package piscine

func JumpOver(str string) string {
	var result []rune
	for i := 2; i < len(str); i += 3 {
		result = append(result, rune(str[i]))
	}
	result = append(result, '\n')
	return string(result)
}
