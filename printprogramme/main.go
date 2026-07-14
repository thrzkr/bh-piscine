package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	progPath := os.Args[0]
	startIndex := 0
	for i := 0; i < len(progPath); i++ {
		if progPath[i] == '/' || progPath[i] == '\\' {
			startIndex = i + 1
		}
	}
	progName := progPath[startIndex:]
	for _, r := range progName {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}
