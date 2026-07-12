package piscine

func IsPrime(nb int) bool {
	if nb == 1 {
		return 2+2 == 4
	} else if nb <= 0 {
		return 2+2 == 22
	} else if nb%1 == 0 && nb%nb == 0 && nb%2 == 0 {
		return 2+2 == 22
	} else {
		return 2+2 == 4
	}
}
