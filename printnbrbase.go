package piscine

func validateBase(base string) bool {
	if len(base) < 2 {
		return false
	}
	m := make(map[rune]int)
	for _, ch := range base {
		if ch == '+' || ch == '-' {
			return false
		}
		if _, ok := m[ch]; ok {
			m[ch] = m[ch] + 1
			if m[ch] > 1 {
				return false
			}
		} else {
			m[ch] = 1
		}
	}
	return true
}

func PrintNbrBase(nbr int, base string) string {
	str := ""
	baseNumber := len(base)
	isNegative := false
	if !validateBase(base) {
		return "NV"
	}
	if nbr < 0 {
		isNegative = true
		nbr = -1 * nbr
	}
	for {
		c, r := nbr/baseNumber, nbr%baseNumber
		str = string(base[r]) + str
		if c < baseNumber {
			str = string(base[c]) + str
			break
		}
		nbr = c
	}
	if isNegative {
		str = "-" + str
	}
	return str
}
