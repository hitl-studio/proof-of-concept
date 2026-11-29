package root

import (
	"fmt"
	"os"
	"poc/internal/composition/container"
)

func RunApplication() {
	composition := container.New()
	program := composition.MakeProgram()

	if _, err := program.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
