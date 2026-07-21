package piscine

func ForEach(f func(int), a []int) {
	for _, pr := range a {
		f(pr)
	}
}
