package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	count := make(map[string]int)
	items := ""
	for _, r := range str {
		if r == ' ' {
			count[items]++
			items = ""
		} else {
			items += string(r)
		}
	}
	count[items]++
	return count
}
