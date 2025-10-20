package main

import (
	"fmt"
	"os"
	"sort"
)

func main() {
	args := os.Args[1:]

	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		printHelp()
		return
	}

	var insertStr string
	var needOrder bool
	var mainStr string

	for i := 0; i < len(args); i++ {
		arg := args[i]

		if len(arg) > 9 && arg[:9] == "--insert=" {
			insertStr = arg[9:]
		} else if len(arg) > 3 && arg[:3] == "-i=" {
			insertStr = arg[3:]
		} else if arg == "--insert" || arg == "-i" {
			if i+1 < len(args) {
				insertStr = args[i+1]
				i++
			}
		} else if arg == "--order" || arg == "-o" {
			needOrder = true
		} else {
			mainStr = arg
		}
	}

	if insertStr != "" {
		mainStr += insertStr
	}

	if needOrder {
		runes := []rune(mainStr)
		sort.Slice(runes, func(i, j int) bool {
			return runes[i] < runes[j]
		})
		mainStr = string(runes)
	}

	if mainStr != "" {
		fmt.Println(mainStr)
	}
}

func printHelp() {
	fmt.Println("--insert")
	fmt.Println("  -i")
	fmt.Println("	 This flag inserts the string into the string passed as argument.")
	fmt.Println("--order")
	fmt.Println("  -o")
	fmt.Println("	 This flag will behave like a boolean, if it is called it will order the argument.")
}
