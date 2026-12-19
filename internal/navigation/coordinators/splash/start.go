package splash

func (c Coordinator) Start() {
	router := c.Container.MakeNavigationRouter()
	splash := c.Container.MakeSplashModule()

	router.Push(splash)
}
