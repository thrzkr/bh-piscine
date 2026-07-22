package piscine

func Rot14(s string) string {
	runes := []rune(s)
	for i := 0; i < len(runes); i++ {
		if (runes[i] >= 'a' && runes[i] <= 'z') || (runes[i] >= 'A' && runes[i] <= 'Z') {
			if runes[i] >= 'm' && runes[i] <= 'z' {
				runes[i] = runes[i] - 12
			} else if runes[i] >= 'M' && runes[i] <= 'Z' {
				runes[i] = runes[i] - 12
			} else {
				runes[i] = runes[i] + 14
			}
		}
	}
	return string(runes)
}
