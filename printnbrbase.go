package piscine

import "github.com/01-edu/z01"

func PrintNbrBase(nbr int, base string) {
	baseLen := len(base)
	if baseLen < 2 {
		return
	}
	for i := 0; i < baseLen; i++ {
		if base[i] == '+' || base[i] == '-' {
			return
		}
		for j := i + 1; j < baseLen; j++ {
			if base[i] == base[j] {
				return
			}
		}
	}
	n := int64(nbr)
	if n < 0 {
		z01.PrintRune('-')
		n = -n
	}
	if n == 0 {
		z01.PrintRune(rune(base[0]))
		return
	}
	var resolve func(int64)
	resolve = func(num int64) {
		if num == 0 {
			return
		}
		resolve(num / int64(baseLen))
		z01.PrintRune(rune(base[num%int64(baseLen)]))
	}
	resolve(n)
}
