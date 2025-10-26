package main

import (
	"io"
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		_, err := io.Copy(os.Stdout, os.Stdin)
		if err != nil {
			printError("ERROR: " + err.Error())
			return
		}
		return
	}

	hasError := false
	for _, filename := range args {
		file, err := os.Open(filename)
		if err != nil {
			printError("ERROR: open " + filename + ": no such file or directory")
			hasError = true
			break
		}

		_, err = io.Copy(os.Stdout, file)
		file.Close()
		if err != nil {
			printError("ERROR: " + err.Error())
			hasError = true
			break
		}
	}

	if hasError {
		os.Exit(1)
	}
}

func printError(msg string) {
	for _, r := range msg {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}
