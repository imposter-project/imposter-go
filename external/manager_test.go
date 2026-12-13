package external

import (
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/imposter-project/imposter-go/internal/adapter/mode"
	"github.com/imposter-project/imposter-go/internal/config"
	"github.com/imposter-project/imposter-go/internal/version"
	"github.com/imposter-project/imposter-go/pkg/feature"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetPluginNameFromFileName(t *testing.T) {
	tests := []struct {
		name     string
		fileName string
		expected string
	}{
		{
			name:     "Linux plugin file",
			fileName: "plugin-swagger",
			expected: "swagger",
		},
		{
			name:     "Windows plugin file",
			fileName: "plugin-swagger.exe",
			expected: "swagger",
		},
		{
			name:     "Complex plugin name Linux",
			fileName: "plugin-my-complex-plugin",
			expected: "my-complex-plugin",
		},
		{
			name:     "Complex plugin name Windows",
			fileName: "plugin-my-complex-plugin.exe",
			expected: "my-complex-plugin",
		},
		{
			name:     "Plugin with dashes",
			fileName: "plugin-some-long-name",
			expected: "some-long-name",
		},
		{
			name:     "Plugin with dashes Windows",
			fileName: "plugin-some-long-name.exe",
			expected: "some-long-name",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := getPluginNameFromFileName(tt.fileName)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestListRequestedPlugins(t *testing.T) {
	tests := []struct {
		name     string
		configs  []config.Config
		expected []string
	}{
		{
			name:     "Empty configs",
			configs:  []config.Config{},
			expected: nil,
		},
		{
			name: "Single config",
			configs: []config.Config{
				{Plugin: "rest"},
			},
			expected: []string{"rest"},
		},
		{
			name: "Multiple configs with unique plugins",
			configs: []config.Config{
				{Plugin: "rest"},
				{Plugin: "openapi"},
				{Plugin: "soap"},
			},
			expected: []string{"rest", "openapi", "soap"},
		},
		{
			name: "Multiple configs with duplicate plugins",
			configs: []config.Config{
				{Plugin: "rest"},
				{Plugin: "openapi"},
				{Plugin: "rest"},
				{Plugin: "soap"},
				{Plugin: "openapi"},
			},
			expected: []string{"rest", "openapi", "soap"},
		},
		{
			name: "All same plugin",
			configs: []config.Config{
				{Plugin: "rest"},
				{Plugin: "rest"},
				{Plugin: "rest"},
			},
			expected: []string{"rest"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := listRequestedPlugins(tt.configs)
			assert.Equal(t, tt.expected, result)
		})
	}
}

// unsetEnvForTest removes an environment variable for the duration of the
// test, restoring its previous state afterwards. Unlike t.Setenv with an
// empty value, the variable is genuinely absent while the test runs.
func unsetEnvForTest(t *testing.T, key string) {
	t.Helper()
	prev, had := os.LookupEnv(key)
	require.NoError(t, os.Unsetenv(key))
	t.Cleanup(func() {
		if had {
			require.NoError(t, os.Setenv(key, prev))
		} else {
			require.NoError(t, os.Unsetenv(key))
		}
	})
}

func writeFakePlugin(t *testing.T, dir string, name string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(dir, 0755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"), 0755))
}

func TestDiscoverPlugins(t *testing.T) {
	type args struct {
		lambda     bool
		enableFlag string // "" leaves IMPOSTER_EXTERNAL_PLUGINS unset
		pluginDir  string // "" leaves IMPOSTER_PLUGIN_DIR unset
		setup      func(t *testing.T, home string, workDir string)
	}
	tests := []struct {
		name        string
		args        args
		wantDirKind string // home, cwd, custom or unset
		wantPlugins []string
		wantErr     bool
	}{
		{
			name:        "non-Lambda with plugins disabled performs no discovery",
			args:        args{},
			wantDirKind: "unset",
			wantPlugins: nil,
		},
		{
			name:        "non-Lambda explicit false performs no discovery even with plugins present",
			args:        args{enableFlag: "false", setup: writeAtHome},
			wantDirKind: "unset",
			wantPlugins: nil,
		},
		{
			name:        "non-Lambda flag-enabled discovery uses home plugin dir",
			args:        args{enableFlag: "true", setup: writeAtHome},
			wantDirKind: "home",
			wantPlugins: []string{"foo"},
		},
		{
			name:        "non-Lambda flag-enabled discovery errors without plugin dir",
			args:        args{enableFlag: "true"},
			wantDirKind: "home",
			wantErr:     true,
		},
		{
			name:        "Lambda with plugins unset performs no discovery even when plugins are bundled",
			args:        args{lambda: true, setup: writeAtCwd},
			wantDirKind: "unset",
			wantPlugins: nil,
		},
		{
			name:        "Lambda explicit false keeps bundled plugins off",
			args:        args{lambda: true, enableFlag: "false", setup: writeAtCwd},
			wantDirKind: "unset",
			wantPlugins: nil,
		},
		{
			name:        "Lambda enabled defaults plugin dir to bundled plugins directory",
			args:        args{lambda: true, enableFlag: "true", setup: writeAtCwd},
			wantDirKind: "cwd",
			wantPlugins: []string{"foo"},
		},
		{
			name:        "Lambda discovers bundled plugin in versioned subdirectory",
			args:        args{lambda: true, enableFlag: "true", setup: writeAtVersionedSubdir},
			wantDirKind: "cwd",
			wantPlugins: []string{"bar"},
		},
		{
			name:        "IMPOSTER_PLUGIN_DIR overrides the bundled directory on Lambda",
			args:        args{lambda: true, enableFlag: "true", pluginDir: "custom", setup: writeOverride},
			wantDirKind: "custom",
			wantPlugins: []string{"zip"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			feature.Reset()
			t.Cleanup(feature.Reset)

			home := t.TempDir()
			// os.UserHomeDir consults HOME on Unix and USERPROFILE on Windows
			t.Setenv("HOME", home)
			t.Setenv("USERPROFILE", home)
			unsetEnvForTest(t, mode.EnvLambdaFunctionName)
			unsetEnvForTest(t, "IMPOSTER_EXTERNAL_PLUGINS")
			unsetEnvForTest(t, "IMPOSTER_PLUGIN_DIR")

			var pluginDirOverride string
			if tt.args.lambda {
				t.Setenv(mode.EnvLambdaFunctionName, "test-function")
			}
			if tt.args.enableFlag != "" {
				t.Setenv("IMPOSTER_EXTERNAL_PLUGINS", tt.args.enableFlag)
			}
			if tt.args.pluginDir != "" {
				pluginDirOverride = t.TempDir()
				t.Setenv("IMPOSTER_PLUGIN_DIR", pluginDirOverride)
			}

			workDir := t.TempDir()
			t.Chdir(workDir)

			if tt.args.setup != nil {
				tt.args.setup(t, home, workDir)
			}

			pluginDir = ""

			err := discoverPlugins()
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)

			cwd, err := os.Getwd()
			require.NoError(t, err)

			if tt.wantDirKind == "unset" {
				// disabled discovery must not resolve or read any directory
				assert.Empty(t, pluginDir, "no plugin directory should be resolved while disabled")
			} else {
				var wantDir string
				switch tt.wantDirKind {
				case "home":
					wantDir = filepath.Join(home, ".imposter", "plugins")
				case "cwd":
					wantDir = filepath.Join(cwd, "plugins")
				case "custom":
					wantDir = filepath.Clean(pluginDirOverride)
				}
				assert.Equal(t, wantDir, pluginDir)
			}

			var found []string
			for name := range pluginMap {
				found = append(found, name)
			}
			sort.Strings(found)
			assert.Equal(t, tt.wantPlugins, found)
			assert.Equal(t, len(tt.wantPlugins) > 0, hasPlugins)
		})
	}
}

func writeAtHome(t *testing.T, home string, workDir string) {
	writeFakePlugin(t, filepath.Join(home, ".imposter", "plugins"), "plugin-foo")
}

func writeAtCwd(t *testing.T, home string, workDir string) {
	writeFakePlugin(t, filepath.Join(workDir, "plugins"), "plugin-foo")
}

func writeAtVersionedSubdir(t *testing.T, home string, workDir string) {
	writeFakePlugin(t, filepath.Join(workDir, "plugins", version.Version), "plugin-bar")
}

func writeOverride(t *testing.T, home string, workDir string) {
	// the bundled directory also contains a plugin, which must be ignored
	// in favour of IMPOSTER_PLUGIN_DIR
	writeFakePlugin(t, filepath.Join(workDir, "plugins"), "plugin-ignored")
	writeFakePlugin(t, filepath.Clean(os.Getenv("IMPOSTER_PLUGIN_DIR")), "plugin-zip")
}
