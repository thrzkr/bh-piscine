package piscine

func Sqrt(n int) int {
	// n is the power
	if n == 1 {
		return 1
	}
	for a := 0; a <= n/2; a++ {
		if n == IterativePower(a, 2) {
			return a
		}
	}
	return 0
}
