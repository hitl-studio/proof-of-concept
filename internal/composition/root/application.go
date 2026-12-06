package root

import (
	"context"
	"poc/internal/composition/container"
)

func RunApplication() error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	composition := container.New(ctx)
	program := composition.MakeProgram()

	if _, err := program.Run(); err != nil {
		return err
	}

	return nil
}
