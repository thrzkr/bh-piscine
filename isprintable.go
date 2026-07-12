package piscine

func IsPrintable(s string) bool {
	runes := []rune(s)
	cas := true
	for i := 0; i <= len(runes)-1; i++ {
		if runes[i] < 32 || runes[i] == 127 {
			cas = false
			break
		}
	}
	return cas
}
