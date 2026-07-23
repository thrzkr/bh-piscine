package piscine

func Compact(ptr *[]string) int {
	var compactSlice []string
	for _, val := range *ptr {
		if val != "" {
			compactSlice = append(compactSlice, val)
		}
	}
	*ptr = compactSlice
	return len(compactSlice)
}
