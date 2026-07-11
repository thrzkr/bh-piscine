package piscine

func Fibonacci(index int) int {
	pre, cur := 1, 0
	for range index - 1 {
		pre, cur = cur, cur+pre
	}
	return cur
}
