package container

import (
	"poc/internal/presentation/app"
	"poc/internal/presentation/splash"
)

const applicationVersion = "0.0.1"

// Scope

func (c *Composition) MakeAppModule() *app.Model {
	if c.appModule != nil {
		return c.appModule
	}

	c.appModule = app.New(c)

	return c.appModule
}

func (c *Composition) MakeSplashModule() *splash.Model {
	if c.splashModule != nil {
		return c.splashModule
	}

	c.splashModule = splash.New(c.appContext, c, splash.Config{
		Version: applicationVersion,
	})

	return c.splashModule
}
