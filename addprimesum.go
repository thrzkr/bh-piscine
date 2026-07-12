package piscine

func IsCapitalized(s string) bool {
	var cas bool
	if len(s) == 0 {
		cas = false
		return cas
	} else {
		for i := 0; i < len(s); i++ {
			a := s[i]
			if a == ' ' || a == '\n' || a == '\t' || a == '\r' {
				cas = false
				continue
			}
			if !cas == true {
				cas = true
				if a >= 'a' && a <= 'z' {
					return false
				}
			}
		}
	}
	return cas
}
