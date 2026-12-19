package splash

import (
	"poc/internal/navigation"
	"poc/internal/presentation"
)

type Container interface {
	MakeNavigationRouter() *navigation.Router
	MakeSplashModule() *presentation.Splash
}

type Coordinator struct {
	Container Container
}
