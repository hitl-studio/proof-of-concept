package styles

type Theme struct {
	ID     string
	Colors Colors
}

type Colors struct {
	ForegroundStrong            string
	Foreground                  string
	ForegroundMuted             string
	Border                      string
	Accent                      string
	SelectionForeground         string
	SelectionInactive           string
	SelectionInactiveForeground string
	StatusBarBackground         string
}
