package main

import (
	"boilerplate/internal/cmd"
	"fmt"
	"os"
)

func main() {
	if err := cmd.Execute(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
