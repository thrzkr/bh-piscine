package piscine

func Index(s string, toFind string) int {
	slen := len(s)
	tflen := len(toFind)
	var found int
	if tflen > slen {
		return -1
	}
	for i := 0; i <= slen-tflen; i++ {
		if s[i:i+tflen] == toFind {
			found = i
			return found
		}
	}
	return -1
}
