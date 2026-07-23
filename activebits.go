package piscine

func ActiveBits(n int) int {
	cnt := 0
	for n != 0 {
		cnt += n % 2
		n /= 2
	}
	return cnt
}
