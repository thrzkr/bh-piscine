package piscine

func AppendRange(min, max int) []int {
	if min > max {
		return nil
	}

	var result []int
	for i := min; min < max; i++ {
		result = append(result, i)
	}
	return result
}
