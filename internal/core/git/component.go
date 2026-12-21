package git

import (
	"os/exec"
	"strings"
)

type Manager struct{}

func (c *Manager) CurrentBranch(path string) string {
	if path == "" {
		return ""
	}

	output, err := exec.Command("git", "-C", path, "symbolic-ref", "--quiet", "--short", "HEAD").Output()
	if err != nil {
		return ""
	}

	return strings.TrimSpace(string(output))
}
