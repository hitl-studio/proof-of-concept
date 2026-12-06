package tree

// TODO: [akarataev] extract an overlay to new package

type overlay struct {
	files map[string]*fileState
}

type fileState struct {
	base    fileVersion
	current fileVersion
}

type fileVersion struct {
	path    string
	content string
	exists  bool
}

func newOverlay() *overlay {
	return &overlay{
		files: make(map[string]*fileState),
	}
}
