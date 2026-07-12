package piscine

func IsUpper(s string) bool {
	runes := []rune(s)
	cas := true
	for i := 0; i <= len(runes)-1; i++ {
		if !(runes[i] >= 'A' && runes[i] <= 'Z') {
			cas = false
			break
		}
	}
	return cas
}
