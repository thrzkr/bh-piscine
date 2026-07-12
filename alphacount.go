package piscine

func AlphaCount(s string) int {
	count := 0
	runes := []rune(s)
	for i := 0; i < len(s); i++ {
		g := runes[i]
		if (g >= 'a' && g <= 'z') || (g >= 'A' && g <= 'Z') {
			count++
		}
	}
	return count
}
