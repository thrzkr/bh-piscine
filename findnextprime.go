package piscine

func FindNextPrime(nb int) int {
	if nb < 2 {
		return 2
	}
	next := nb + 1
	for !IsPrime(next) {
		next++
	}
	return next
}
