package piscine

func IterativeFactorial(nb int) int {
	// Factorial is undefined for negative numbers
	if nb < 0 {
		return 0
	}
	
	// The factorial of 0 or 1 is 1
	result := 1
	
	// Multiply numbers sequentially from 1 up to nb
	for i := 1; i <= nb; i++ {
		result = result * i
	}
	
	return result
}
