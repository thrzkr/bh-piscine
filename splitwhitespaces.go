package piscine

func SplitWhiteSpaces(str string) []string {
	var result []string
	var word string
	for i, c := range str {
		if c != ' ' && c != '\n' && c != '\t' {
			word += string(c)
		}
		if (c == ' ' || c == '\n' || c == '\t' || i == len(str)-1) && word != "" {
			result = append(result, word)
			word = ""
		}
	}
	return result
}
