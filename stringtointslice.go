package piscine

func StringToIntSlice(str string) []int {
	if str == "" {
		return nil
	}
	result := make([]int, len(str))
	for i, r := range str {
		result[i] = int(r)
	}
	return result
}
