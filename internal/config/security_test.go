package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMain(m *testing.M) {
	// Run tests
	code := m.Run()
	os.Exit(code)
}

// TestLoadConfig_WithSecurity verifies that root-level security is parsed
// and kept on the configuration, to be evaluated when requests are handled,
// rather than being turned into interceptors.
func TestLoadConfig_WithSecurity(t *testing.T) {
	tempDir := t.TempDir()

	configContent := `plugin: rest
security:
  default: Deny
  conditions:
  - effect: Permit
    requestHeaders:
      Authorization: s3cr3t
    queryParams:
      apiKey: key123
    formParams:
      token: token456
  - effect: Deny
    requestHeaders:
      X-API-Key:
        operator: Matches
        value: "^bad-.*$"
resources:
  - path: /test
    response:
      content: test response
      statusCode: 200`

	err := os.WriteFile(filepath.Join(tempDir, "test-config.yaml"), []byte(configContent), 0644)
	require.NoError(t, err)

	configs, err := LoadConfig(tempDir, &ImposterConfig{})
	require.NoError(t, err)
	require.Len(t, configs, 1)

	cfg := configs[0]
	require.Empty(t, cfg.Interceptors, "security should not generate interceptors")
	require.NotNil(t, cfg.Security)
	require.Equal(t, "Deny", cfg.Security.Default)
	require.Len(t, cfg.Security.Conditions, 2)

	permit := cfg.Security.Conditions[0]
	require.Equal(t, "Permit", permit.Effect)
	require.Equal(t, StringMatcher("s3cr3t"), permit.RequestHeaders["Authorization"].Matcher)
	require.Equal(t, StringMatcher("key123"), permit.QueryParams["apiKey"].Matcher)
	require.Equal(t, StringMatcher("token456"), permit.FormParams["token"].Matcher)

	deny := cfg.Security.Conditions[1]
	require.Equal(t, "Deny", deny.Effect)
	require.Equal(t, MatchCondition{Operator: "Matches", Value: "^bad-.*$"}, deny.RequestHeaders["X-API-Key"].Matcher)
}

// TestLoadConfig_WithResourceSecurity verifies that resource-level security
// stays on its resource, and does not affect the configuration's interceptors
// or other resources.
func TestLoadConfig_WithResourceSecurity(t *testing.T) {
	tempDir := t.TempDir()

	configContent := `plugin: rest
resources:
  - path: /public
    response:
      content: public
  - path: /protected
    security:
      default: Deny
      conditions:
        - effect: Permit
          requestHeaders:
            X-Key: secret
    response:
      content: protected`

	err := os.WriteFile(filepath.Join(tempDir, "test-config.yaml"), []byte(configContent), 0644)
	require.NoError(t, err)

	configs, err := LoadConfig(tempDir, &ImposterConfig{})
	require.NoError(t, err)
	require.Len(t, configs, 1)

	cfg := configs[0]
	require.Nil(t, cfg.Security)
	require.Empty(t, cfg.Interceptors, "security should not generate interceptors")
	require.Len(t, cfg.Resources, 2)
	require.Nil(t, cfg.Resources[0].Security)

	security := cfg.Resources[1].Security
	require.NotNil(t, security)
	require.Equal(t, "Deny", security.Default)
	require.Len(t, security.Conditions, 1)
	require.Equal(t, StringMatcher("secret"), security.Conditions[0].RequestHeaders["X-Key"].Matcher)
}

func TestLoadConfig_WebSocketRootSecurity(t *testing.T) {
	publicConfig := `plugin: websocket
resources:
  - path: /public
    response:
      content: public`
	privateConfig := `plugin: websocket
security:
  default: Deny
resources:
  - path: /private
    response:
      content: private`

	type configFile struct {
		name    string
		content string
	}
	tests := []struct {
		name  string
		files []configFile
	}{
		{
			name: "public file before private file",
			files: []configFile{
				{name: "a-public-config.yaml", content: publicConfig},
				{name: "b-private-config.yaml", content: privateConfig},
			},
		},
		{
			name: "private file before public file",
			files: []configFile{
				{name: "a-private-config.yaml", content: privateConfig},
				{name: "b-public-config.yaml", content: publicConfig},
			},
		},
		{
			name: "public document before private document",
			files: []configFile{
				{name: "websocket-config.yaml", content: publicConfig + "\n---\n" + privateConfig},
			},
		},
		{
			name: "private document before public document",
			files: []configFile{
				{name: "websocket-config.yaml", content: privateConfig + "\n---\n" + publicConfig},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tempDir := t.TempDir()
			for _, file := range tt.files {
				err := os.WriteFile(filepath.Join(tempDir, file.name), []byte(file.content), 0644)
				require.NoError(t, err)
			}

			configs, err := LoadConfig(tempDir, &ImposterConfig{})

			require.Nil(t, configs)
			require.EqualError(t, err, "cannot merge websocket configurations with different root security policies")
		})
	}
}
