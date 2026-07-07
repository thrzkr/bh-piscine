package piscine

func main() {
	age := 30
	var pAge *int = &age

	pCount := new(int)
	*pCount = 10
}
