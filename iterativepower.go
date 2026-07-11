package piscine

func IterativePower(nb int, power int) int {
	if nb == 0 || nb > 20 || power < 0 {
		return 0
	} else if power == 0 {
		return 1
	} else if power == 1 {
		return nb
	} else {
		result := 1
		if nb < 0 {
			nb = -nb
		}
		for i := 1; i < power+1; i++ {
			result = result * nb
		}
		if power%2 != 0 {
			result = -result
		}
		if power%2 != 0 && nb > 0 {
			result = -result
		}
		return result
	}
}
