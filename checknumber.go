package piscine

func Checknumb(arg string) bool {
	if len(arg) == 0 {
		return false
	}
	for i := 0; i < len(arg); i++ {
		a := arg[i]
		if a < '0' || a > '9' {
			return false
		}
	}
	return true
}
