package commands

import (
	"os"
	"testing"

	"github.com/go-git/go-git/v6"
	"github.com/stretchr/testify/require"
)

// withTempGitDir creates a temporary directory for testing Git commands
func withTempGitDir(t *testing.T) (string, func()) {
	t.Helper()

	tmpDir, err := os.MkdirTemp("", "freight-test-*")
	require.NoError(t, err)

	origWd, err := os.Getwd()
	require.NoError(t, err)

	err = os.Chdir(tmpDir)
	require.NoError(t, err)

	// create the git repo
	_, err = git.PlainInit(tmpDir, false)
	require.NoError(t, err)

	// create the hooks dir because PlainInit doesn't create it
	err = os.MkdirAll(".git/hooks", 0o755)
	require.NoError(t, err)

	cleanup := func() {
		_ = os.Chdir(origWd)
		_ = os.RemoveAll(tmpDir)
	}

	return tmpDir, cleanup
}
