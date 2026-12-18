package openapi

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/imposter-project/imposter-go/pkg/feature"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFileReferencesAllowed(t *testing.T) {
	tests := []struct {
		name             string
		downloadedSpec   bool
		environmentValue string
		setEnvironment   bool
		want             bool
	}{
		{name: "local specification uses default", want: true},
		{name: "local specification opt out", environmentValue: "false", setEnvironment: true, want: false},
		{name: "downloaded specification unset", downloadedSpec: true, want: false},
		{name: "downloaded specification false", downloadedSpec: true, environmentValue: "false", setEnvironment: true, want: false},
		{name: "downloaded specification unrecognised value", downloadedSpec: true, environmentValue: "yes", setEnvironment: true, want: false},
		{name: "downloaded specification explicit true", downloadedSpec: true, environmentValue: "true", setEnvironment: true, want: true},
		{name: "downloaded specification mixed case and whitespace", downloadedSpec: true, environmentValue: " TrUe ", setEnvironment: true, want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			feature.Reset()
			t.Cleanup(feature.Reset)
			t.Setenv(flagAllowFileRefs.EnvVar, tt.environmentValue)
			if !tt.setEnvironment {
				require.NoError(t, os.Unsetenv(flagAllowFileRefs.EnvVar))
			}

			assert.Equal(t, tt.want, fileReferencesAllowed(tt.downloadedSpec))
		})
	}
}

func TestOpenAPIParser_DownloadedFileRefsDisabledByDefault(t *testing.T) {
	feature.Reset()
	t.Cleanup(feature.Reset)
	t.Setenv(flagAllowFileRefs.EnvVar, "")
	require.NoError(t, os.Unsetenv(flagAllowFileRefs.EnvVar))

	workingDir, err := os.Getwd()
	require.NoError(t, err)
	specFile := filepath.Join(workingDir, "testdata/externalFileRef/main.yaml")

	parser, err := newOpenAPIParser(specFile, true, parserOptions{
		downloadedSpec:    true,
		fileReferenceRoot: filepath.Dir(specFile),
	})
	assert.Error(t, err)
	assert.Nil(t, parser)
}

func TestOpenAPIParser_DownloadedFileRefsExplicitOptIn(t *testing.T) {
	feature.Reset()
	t.Cleanup(feature.Reset)
	t.Setenv(flagAllowFileRefs.EnvVar, "true")

	workingDir, err := os.Getwd()
	require.NoError(t, err)
	specFile := filepath.Join(workingDir, "testdata/externalFileRef/main.yaml")

	parser, err := newOpenAPIParser(specFile, false, parserOptions{
		downloadedSpec:    true,
		fileReferenceRoot: filepath.Dir(specFile),
	})
	require.NoError(t, err)
	require.NotNil(t, parser)
	require.Len(t, parser.GetOperations(), 1)

	responses := parser.GetOperations()[0].Responses[200]
	require.Len(t, responses, 1)
	example, err := generateExampleJSON(responses[0].SparseResponse, defaultExampleName)
	require.NoError(t, err)
	assert.JSONEq(t, `{"id": 10, "username": "theUser"}`, example)
}

func TestOpenAPIParser_DownloadedFileRefsRejectEscapes(t *testing.T) {
	parentDir := t.TempDir()
	rootDir := filepath.Join(parentDir, "config")
	outsideDir := filepath.Join(parentDir, "outside")
	downloadDir := filepath.Join(parentDir, "downloaded")
	require.NoError(t, os.Mkdir(rootDir, 0o755))
	require.NoError(t, os.Mkdir(outsideDir, 0o755))
	require.NoError(t, os.Mkdir(downloadDir, 0o755))

	insidePath := filepath.Join(rootDir, "inside.yaml")
	outsidePath := filepath.Join(outsideDir, "secret.yaml")
	require.NoError(t, os.WriteFile(insidePath, []byte("inside"), 0o600))
	require.NoError(t, os.WriteFile(outsidePath, []byte("top-secret"), 0o600))

	tests := []struct {
		name          string
		reference     string
		wantErrSubstr string
	}{
		{name: "absolute path inside root", reference: insidePath, wantErrSubstr: "absolute file reference"},
		{name: "absolute path outside root", reference: outsidePath, wantErrSubstr: "absolute file reference"},
		{name: "traversing path", reference: "../outside/secret.yaml", wantErrSubstr: "escapes the approved root"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			feature.Reset()
			t.Cleanup(feature.Reset)
			t.Setenv(flagAllowFileRefs.EnvVar, "true")

			spec := `openapi: 3.0.2
info:
  title: Downloaded reference test
  version: 1.0.0
paths:
  /users:
    get:
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema:
                $ref: ` + strconv.Quote(tt.reference) + "\n"
			specFile := filepath.Join(downloadDir, "spec.yaml")
			require.NoError(t, os.WriteFile(specFile, []byte(spec), 0o600))

			parser, err := newOpenAPIParser(specFile, true, parserOptions{
				downloadedSpec:    true,
				fileReferenceRoot: rootDir,
			})
			require.Error(t, err)
			assert.Nil(t, parser)
			assert.Contains(t, err.Error(), tt.wantErrSubstr)
			assert.NotContains(t, err.Error(), "top-secret")
		})
	}
}
