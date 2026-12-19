package models

// ACPOption describes a value available for selection in an ACP session
// configuration option.
type ACPOption struct {
	ID          string
	Name        string
	Description string
}

// ACPOptions contains the values available for an ACP session configuration
// option and identifies the value currently selected by the agent.
type ACPOptions struct {
	CurrentID string
	Options   []ACPOption
}

// ACPModelOptions contains the model and reasoning options available in the
// active ACP session. Either option set may be empty when the agent does not
// provide the corresponding session configuration category.
type ACPModelOptions struct {
	Models    ACPOptions
	Reasoning ACPOptions
}
