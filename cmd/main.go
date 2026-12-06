package main

import (
	"fmt"
	"os"
	"poc/internal/composition/root"
)

func main() {
	if err := root.RunApplication(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
