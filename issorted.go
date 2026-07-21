package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	acend := true
	decend := true
	for i := 0; i < len(a)-1; i++ {
		if f(a[i], a[i+1]) < 0 {
			decend = false
		}
	}
	for i := 0; i < len(a)-1; i++ {
		if f(a[i], a[i+1]) > 0 {
			acend = false
		}
	}
	return acend || decend
}
