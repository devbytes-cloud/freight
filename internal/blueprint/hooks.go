package blueprint

import (
	"fmt"

	"github.com/devbytes-cloud/freight/internal/githooks"

	"github.com/devbytes-cloud/freight/internal/validate"
)

// NewGitHook creates a new BluePrint for a specific Git hook.
func NewGitHook(gh *githooks.GitHook) (*BluePrint, error) {
	dir, err := validate.CurrentWD()
	if err != nil {
		return nil, err
	}

	path := struct {
		Path string
		Type string
	}{
		Path: dir,
		Type: gh.Name,
	}

	absPath := fmt.Sprintf("%s/%s", dir, gh.Path)
	return NewBluePrint(gh.Name, absPath, gh.Template, path), nil
}
