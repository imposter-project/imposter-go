package openapi

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfinedFileSystemOpensFilesWithinRoot(t *testing.T) {
	parentDir := t.TempDir()
	rootDir := filepath.Join(parentDir, "config")
	require.NoError(t, os.Mkdir(rootDir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(rootDir, "allowed.yaml"), []byte("allowed"), 0o600))
	require.NoError(t, os.Symlink(filepath.Join(rootDir, "allowed.yaml"), filepath.Join(rootDir, "alias.yaml")))

	fileSystem, err := newConfinedFileSystem(rootDir)
	require.NoError(t, err)
	assert.Empty(t, fileSystem.GetFiles())

	for _, name := range []string{"allowed.yaml", "alias.yaml"} {
		file, err := fileSystem.Open(name)
		require.NoError(t, err)
		contents, err := io.ReadAll(file)
		require.NoError(t, err)
		require.NoError(t, file.Close())
		assert.Equal(t, "allowed", string(contents))

		info, err := fileSystem.Stat(name)
		require.NoError(t, err)
		assert.False(t, info.IsDir())
	}
}

func TestConfinedFileSystemRejectsPathsOutsideRoot(t *testing.T) {
	parentDir := t.TempDir()
	rootDir := filepath.Join(parentDir, "config")
	outsideDir := filepath.Join(parentDir, "outside")
	require.NoError(t, os.Mkdir(rootDir, 0o755))
	require.NoError(t, os.Mkdir(outsideDir, 0o755))
	insidePath := filepath.Join(rootDir, "inside.yaml")
	outsidePath := filepath.Join(outsideDir, "secret.yaml")
	require.NoError(t, os.WriteFile(insidePath, []byte("inside"), 0o600))
	require.NoError(t, os.WriteFile(outsidePath, []byte("secret"), 0o600))
	require.NoError(t, os.Symlink(outsidePath, filepath.Join(rootDir, "escape.yaml")))

	fileSystem, err := newConfinedFileSystem(rootDir)
	require.NoError(t, err)

	tests := []struct {
		name string
		path string
	}{
		{name: "absolute path inside root", path: insidePath},
		{name: "absolute path outside root", path: outsidePath},
		{name: "traversing path", path: "../outside/secret.yaml"},
		{name: "nested traversing path", path: "nested/../../outside/secret.yaml"},
		{name: "symbolic link escape", path: "escape.yaml"},
		{name: "Windows absolute path", path: `C:\outside\secret.yaml`},
		{name: "Windows drive-relative path", path: `C:outside\secret.yaml`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file, err := fileSystem.Open(tt.path)
			assert.Error(t, err)
			assert.Nil(t, file)

			info, err := fileSystem.Stat(tt.path)
			assert.Error(t, err)
			assert.Nil(t, info)
		})
	}
}

func TestNewConfinedFileSystemRejectsInvalidRoot(t *testing.T) {
	fileSystem, err := newConfinedFileSystem("")
	assert.Error(t, err)
	assert.Nil(t, fileSystem)

	rootFile := filepath.Join(t.TempDir(), "root.yaml")
	require.NoError(t, os.WriteFile(rootFile, []byte("root"), 0o600))
	fileSystem, err = newConfinedFileSystem(rootFile)
	assert.Error(t, err)
	assert.Nil(t, fileSystem)
}
