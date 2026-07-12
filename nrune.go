package piscine

func NRune(s string, n int) rune {
	term := []rune(s)
	if n-1 < 0 || n-1 >= len(term) {
		return 0
	}
	return term[n-1]
}
