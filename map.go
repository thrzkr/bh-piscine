package piscine

func Map(f func(int) bool, a []int) []bool {
	boolRs := make([]bool, len(a))
	for i := 0; i < len(a); i++ {
		boolRs[i] = f(a[i])
	}
	return boolRs
}
