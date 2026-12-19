package models

// ACPConfiguration contains the command required to start an ACP agent.
type ACPConfiguration struct {
	Executable string
	Arguments  []string
}

// ACPModelConfiguration identifies the model and reasoning level selected for
// an ACP agent. Empty identifiers mean that the agent's current values should
// be used.
type ACPModelConfiguration struct {
	ModelID     string
	ReasoningID string
}

// ThemeConfiguration identifies the application theme selected by the user.
// An empty identifier means that the default application theme should be used.
type ThemeConfiguration struct {
	ThemeID string
}

// SettingKeyType identifies a persisted application setting.
type SettingKeyType string

const (
	SettingKeyACPConfiguration      SettingKeyType = "acp"
	SettingKeyACPModelConfiguration SettingKeyType = "acp_model"
	SettingKeyThemeConfiguration    SettingKeyType = "theme"
)
