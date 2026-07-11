package piscine

func Fibonacci(index int) int {
	switch index {
	case 1:
		return 0
	case 2:
		return 1
	default:
		return (Fibonacci(index-1) + Fibonacci(index-2))
	}
}
