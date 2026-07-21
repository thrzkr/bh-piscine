package piscine

func Any(f func(string) bool, a []string) bool {
	for _, pr := range a {
		f(pr)
		if f(pr) {
			return true
		}
	}
	return false
}
