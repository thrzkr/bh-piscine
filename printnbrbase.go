package piscine

import "github.com/01-edu/z01"

func PrintNbrBase(nbr int, base string) {
	baseLen := len(base)
	if baseLen < 2 {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}
	for i := 0; i < baseLen; i++ {
		if base[i] == '+' || base[i] == '-' {
			z01.PrintRune('N')
			z01.PrintRune('V')
			return
		}
		for j := i + 1; j < baseLen; j++ {
			if base[i] == base[j] {
				z01.PrintRune('N')
				z01.PrintRune('V')
				return
			}
		}
	}
	if nbr == 0 {
		z01.PrintRune(rune(base[0]))
		return
	}
	var n uint64
	if nbr < 0 {
		z01.PrintRune('-')
		if nbr == -9223372036854775808 {
			n = 9223372036854775808
		} else {
			n = uint64(-nbr)
		}
	} else {
		n = uint64(nbr)
	}
	var result []rune
	for n > 0 {
		remainder := n % uint64(baseLen)
		result = append(result, rune(base[remainder]))
		n /= uint64(baseLen)
	}
	for i := len(result) - 1; i >= 0; i-- {
		z01.PrintRune(result[i])
	}
}
