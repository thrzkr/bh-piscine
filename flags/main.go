package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		for _, r := range "--insert\n  -i\n\t This flag inserts the string into the string passed as argument.\n--order\n  -o\n\t This flag will behave like a boolean, if it is called it will order the argument.\n" {
			z01.PrintRune(r)
		}
		return
	}
	var strToModify string
	var insertStr string
	var order bool
	var help bool
	for _, arg := range args {
		if arg == "-h" || arg == "--help" {
			help = true
		} else if arg == "-o" || arg == "--order" {
			order = true
		} else if len(arg) >= 3 && arg[:3] == "-i=" {
			insertStr = arg[3:]
		} else if len(arg) >= 9 && arg[:9] == "--insert=" {
			insertStr = arg[9:]
		} else {
			strToModify = arg
		}
	}
	if help {
		for _, r := range "--insert\n  -i\n\t This flag inserts the string into the string passed as argument.\n--order\n  -o\n\t This flag will behave like a boolean, if it is called it will order the argument.\n" {
			z01.PrintRune(r)
		}
		return
	}
	resultStr := strToModify + insertStr
	result := []rune(resultStr)
	if order {
		for i := 0; i < len(result)-1; i++ {
			for j := 0; j < len(result)-i-1; j++ {
				if result[j] > result[j+1] {
					result[j], result[j+1] = result[j+1], result[j]
				}
			}
		}
	}
	for _, r := range result {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}
