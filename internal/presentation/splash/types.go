package splash

type action int

const (
	actionNewSession action = iota
	actionSwitchModel
	actionSwitchReasoning
	actionAddACP
	actionRemoveACP
	actionThemes
	actionQuit
)

type operation int

const (
	operationNone operation = iota
	operationConfiguringACP
	operationRemovingACP
	operationLoadingModelOptions
	operationSelectingModel
	operationSelectingReasoning
)

type connectionState int

const (
	connectionDisconnected connectionState = iota
	connectionConnected
)
