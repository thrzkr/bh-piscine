package piscine

func main() {
	age := 30
	var page *int = &age

	println(page)
	println(*page)

	pCount := new(int)
	*pCount = 10
	println(*pCount)
}
