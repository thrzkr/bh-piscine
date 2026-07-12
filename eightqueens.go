package piscine

import "github.com/01-edu/z01"

func EightQueens() {
	const N = 8
	var position [N]int
	var cols, diag1, diag2 int
	var solve func(k int)
	solve = func(k int) {
		if k == N {
			for i := 0; i < N; i++ {
				z01.PrintRune(rune('1' + position[i]))
			}
			z01.PrintRune('\n')
			return
		}
		for i := 0; i < N; i++ {
			colBit := 1 << i
			d1Bit := 1 << (k + i)
			d2Bit := 1 << (k - i + N - 1)
			if (cols&colBit) == 0 && (diag1&d1Bit) == 0 && (diag2&d2Bit) == 0 {
				position[k] = i
				cols |= colBit
				diag1 |= d1Bit
				diag2 |= d2Bit
				solve(k + 1)
				cols &= ^colBit
				diag1 &= ^d1Bit
				diag2 &= ^d2Bit
			}
		}
	}
	solve(0)
}
