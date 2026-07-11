package piscine

func RecursivePower(nb int, power int) int {
	a := nb
	if power < 0 {
		return 0
	} else {
		if power == 0 {
			return 1
		}
		a = a * RecursivePower(a, power-1)
	}
	return a
}
