package piscine

func IterativePower(nb int, power int) int {
	if nb == 0 || nb > 20 {
		return 0
	} else {
		result := 1
		if nb < 0 {
			nb = -nb
		}
		for i := 1; i < power+1; i++ {
			result = result * nb
		}
		return result
	}
}
