package main

import (
	"fmt"
	"piscine"
)

func main() {
	for i := 1; i <= 20; i++ {
		fmt.Println(i, piscine.Fibonacci(i))
	}
}
