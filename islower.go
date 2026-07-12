package piscine

func IsLower(s string) bool {
	runes := []rune(s)
	cas := true
	for i := 0; i <= len(runes)-1; i++ {
		if !(runes[i] >= 'a' && runes[i] <= 'z') {
			cas = false
			break
		}
	}
	return cas
}
