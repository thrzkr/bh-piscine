package main

import (
	"fmt"
	"piscine"
)

func main() {
	for i := 1; i <= 100; i++ {
		fmt.Println(piscine.Sqrt(i))
	}
}
