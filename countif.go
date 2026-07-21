package piscine

func CountIf(f func(string) bool, tab []string) int {
	count := 0
	for _, pr := range tab {
		f(pr)
		if f(pr) {
			count++
		}
	}
	return count
}
