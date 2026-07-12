package piscine

func CountChar(str string, c rune) int {
	count := 0
	if len(str) == 0 {
		return 0
	} else {
		for i := 0; i < len(str); i++ {
			a := str[i]
			if c == rune(a) {
				count++
			}
		}
		return count
	}
}
