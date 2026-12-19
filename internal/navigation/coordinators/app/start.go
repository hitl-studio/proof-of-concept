package app

func (c Coordinator) Start() {
	coordinator := c.Container.MakeSplashCoordinator()
	coordinator.Start()
}
