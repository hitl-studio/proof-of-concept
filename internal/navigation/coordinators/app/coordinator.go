package app

import (
	"poc/internal/navigation/coordinators/splash"
)

type Container interface {
	MakeSplashCoordinator() splash.Coordinator
}

type Coordinator struct {
	Container Container
}
