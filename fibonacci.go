package piscine

func Fibonacci(index int) int {
	pre, cur := 1, 0
	for i := 1; i <= index-1; i++ {
		pre, cur = cur, cur+pre
	}
	return cur
}
