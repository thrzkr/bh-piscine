package piscine

func Sqrt(n int) int {
	// n is the power
	if n == 0 {
		return 0
	}
	for a := 1; a <= n/2; a++ {
		if n == IterativePower(a, 2) {
			return a
		}
	}
	return 0
}
