package container

import (
	"poc/internal/navigation"
	"poc/internal/navigation/coordinators"
)

// Scope

func (c *Composition) MakeNavigationRouter() *navigation.Router {
	if c.navigationRouter != nil {
		return c.navigationRouter
	}

	c.navigationRouter = &navigation.Router{}
	return c.navigationRouter
}

// Transient

func (c *Composition) MakeSplashCoordinator() coordinators.Splash {
	return coordinators.Splash{
		Container: c,
	}
}

func (c *Composition) MakeAppCoordinator() coordinators.App {
	return coordinators.App{
		Container: c,
	}
}
