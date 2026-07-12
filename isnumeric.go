package piscine

func IsNumeric(s string) bool {
	runes := []rune(s)
	cas := true
	for i := 0; i <= len(runes)-1; i++ {
		if !(runes[i] >= '0' && runes[i] <= '9') {
			cas = false
			break
		}
	}
	return cas
}
