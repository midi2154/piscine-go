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
			os.Exit(1)
		}
		return
	}

	exitStatus := 0
	for _, filename := range args {
		file, err := os.Open(filename)
		if err != nil {
			printError("ERROR: open " + filename + ": no such file or directory")
			exitStatus = 1
			continue
		}

		_, err = io.Copy(os.Stdout, file)
		if err != nil {
			printError("ERROR: " + err.Error())
			exitStatus = 1
		}
		file.Close()
	}

	if exitStatus != 0 {
		os.Exit(exitStatus)
	}
}

func printError(msg string) {
	for _, r := range msg {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}
