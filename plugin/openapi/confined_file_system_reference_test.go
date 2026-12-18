package openapi

import (
	"io"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfinedFileSystemValidatesReferences(t *testing.T) {
	parentDir := t.TempDir()
	rootDir := filepath.Join(parentDir, "config")
	outsideDir := filepath.Join(parentDir, "outside")
	require.NoError(t, os.MkdirAll(filepath.Join(rootDir, "schemas"), 0o755))
	require.NoError(t, os.Mkdir(outsideDir, 0o755))

	insidePath := filepath.Join(rootDir, "pet.yaml")
	outsidePath := filepath.Join(outsideDir, "secret.yaml")
	require.NoError(t, os.WriteFile(insidePath, []byte("pet"), 0o600))
	require.NoError(t, os.WriteFile(outsidePath, []byte("secret"), 0o600))
	require.NoError(t, os.Symlink(outsidePath, filepath.Join(rootDir, "escape.yaml")))

	fileSystem, err := newConfinedFileSystem(rootDir)
	require.NoError(t, err)

	tests := []struct {
		name          string
		reference     string
		wantErrSubstr string
	}{
		{name: "fragment only", reference: "#/components/schemas/Pet"},
		{name: "HTTPS reference", reference: "https://example.com/pet.yaml"},
		{name: "HTTP reference", reference: "http://example.com/pet.yaml"},
		{name: "relative reference", reference: "pet.yaml"},
		{name: "traversal within root", reference: "schemas/../pet.yaml"},
		{name: "absolute path inside root", reference: insidePath, wantErrSubstr: "absolute file reference"},
		{name: "absolute path outside root", reference: outsidePath, wantErrSubstr: "absolute file reference"},
		{name: "traversal outside root", reference: "../outside/secret.yaml", wantErrSubstr: "escapes the approved root"},
		{name: "symbolic link escape", reference: "escape.yaml", wantErrSubstr: "escapes the approved root"},
		{name: "Windows absolute path", reference: `C:\outside\secret.yaml`, wantErrSubstr: "absolute file reference"},
		{name: "file URI", reference: "file:///etc/passwd", wantErrSubstr: "absolute file reference"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			document := []byte("$ref: " + strconv.Quote(tt.reference) + "\n")
			err := fileSystem.validateDocument(document, filepath.Join(rootDir, "main.yaml"))
			if tt.wantErrSubstr == "" {
				assert.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErrSubstr)
		})
	}
}

func TestConfinedFileSystemValidatesNestedDocumentReferences(t *testing.T) {
	parentDir := t.TempDir()
	rootDir := filepath.Join(parentDir, "config")
	outsideDir := filepath.Join(parentDir, "outside")
	require.NoError(t, os.MkdirAll(filepath.Join(rootDir, "nested"), 0o755))
	require.NoError(t, os.Mkdir(outsideDir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(rootDir, "pet.yaml"), []byte("pet"), 0o600))
	outsidePath := filepath.Join(outsideDir, "secret.yaml")
	require.NoError(t, os.WriteFile(outsidePath, []byte("secret"), 0o600))

	fileSystem, err := newConfinedFileSystem(rootDir)
	require.NoError(t, err)

	t.Run("allowed relative reference", func(t *testing.T) {
		contents := []byte("$ref: '../pet.yaml'\n")
		require.NoError(t, os.WriteFile(filepath.Join(rootDir, "nested", "allowed.yaml"), contents, 0o600))

		file, err := fileSystem.Open("nested/allowed.yaml")
		require.NoError(t, err)
		defer file.Close()
		actual, err := io.ReadAll(file)
		require.NoError(t, err)
		assert.Equal(t, contents, actual)
	})

	t.Run("escaping relative reference", func(t *testing.T) {
		contents := []byte("$ref: '../../outside/secret.yaml'\n")
		require.NoError(t, os.WriteFile(filepath.Join(rootDir, "nested", "escaping.yaml"), contents, 0o600))

		file, err := fileSystem.Open("nested/escaping.yaml")
		require.Error(t, err)
		assert.Nil(t, file)
		assert.Contains(t, err.Error(), "escapes the approved root")
	})

	t.Run("absolute reference", func(t *testing.T) {
		contents := []byte("$ref: " + strconv.Quote(filepath.Join(rootDir, "pet.yaml")) + "\n")
		require.NoError(t, os.WriteFile(filepath.Join(rootDir, "nested", "absolute.yaml"), contents, 0o600))

		file, err := fileSystem.Open("nested/absolute.yaml")
		require.Error(t, err)
		assert.Nil(t, file)
		assert.Contains(t, err.Error(), "absolute file reference")
	})
}
