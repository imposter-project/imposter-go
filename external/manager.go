package external

import (
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/hashicorp/go-hclog"
	goplugin "github.com/hashicorp/go-plugin"
	"github.com/imposter-project/imposter-go/external/shared"
	"github.com/imposter-project/imposter-go/internal/adapter/mode"
	"github.com/imposter-project/imposter-go/internal/config"
	"github.com/imposter-project/imposter-go/internal/fakedata"
	"github.com/imposter-project/imposter-go/internal/version"
	"github.com/imposter-project/imposter-go/pkg/feature"
	"github.com/imposter-project/imposter-go/pkg/logger"
	"gopkg.in/yaml.v3"
)

var pluginMap map[string]goplugin.Plugin

type LoadedPlugin struct {
	Name   string
	client *goplugin.Client
	impl   *shared.ExternalHandler
}

var pluginDir string
var hasPlugins bool

var flagExternalPluginsEnabled = feature.Register(feature.Flag{
	Name:        "external.pluginsEnabled",
	EnvVar:      "IMPOSTER_EXTERNAL_PLUGINS",
	Default:     false,
	Description: "Enable loading of external (out-of-process) plugins from the plugin directory.",
})
var loaded []LoadedPlugin

// StartExternalPlugins initialises and starts all external plugins defined in the pluginMap,
// passing the current configuration to each plugin.
func StartExternalPlugins(imposterConfig *config.ImposterConfig, configs []config.Config) ([]LoadedPlugin, error) {
	if err := discoverPlugins(); err != nil {
		return nil, fmt.Errorf("failed to discover plugins: %v", err)
	}
	if !hasPlugins {
		logger.Tracef("no external plugins found to load")
		return nil, nil
	}
	logger.Tracef("external plugins enabled")

	hclogger := newBridgeLogger()

	cfg := buildConfig(imposterConfig, configs)

	requestedPlugins := listRequestedPlugins(configs)

	// Only start external plugins that are referenced in the configuration.
	// Plugins that provide additional capabilities (e.g. fake data generation)
	// must be explicitly declared in the config with their plugin name.
	for pluginName, p := range pluginMap {
		if !slices.Contains(requestedPlugins, pluginName) {
			logger.Tracef("skipping external plugin %s: not referenced in config", pluginName)
			continue
		}
		plg := p.(*shared.ExternalPlugin)

		caps, err := start(cfg, pluginName, plg, hclogger)
		if err != nil {
			return nil, fmt.Errorf("failed to start plugin %s: %v", pluginName, err)
		}

		// Register synthetic data providers
		if caps.GenerateSyntheticData {
			logger.Infof("registering synthetic data provider from plugin: %s", pluginName)
			registerSyntheticDataProvider(pluginName)
		}
	}

	logger.Debugf("successfully loaded %d external plugins", len(loaded))
	return loaded, nil
}

// registerSyntheticDataProvider registers a loaded plugin as a synthetic data provider.
func registerSyntheticDataProvider(pluginName string) {
	for _, l := range loaded {
		if l.Name == pluginName {
			impl := *l.impl
			fakedata.RegisterProvider(&externalSyntheticDataProvider{handler: impl})
			return
		}
	}
}

// externalSyntheticDataProvider wraps an ExternalHandler to implement fakedata.Provider.
type externalSyntheticDataProvider struct {
	handler shared.ExternalHandler
}

func (p *externalSyntheticDataProvider) GenerateFakeData(req fakedata.Request) fakedata.Response {
	resp, err := p.handler.GenerateSyntheticData(shared.SyntheticDataRequest{
		ExprCategory: req.ExprCategory,
		ExprProperty: req.ExprProperty,
		PropertyName: req.PropertyName,
		Format:       req.Format,
	})
	if err != nil {
		logger.Errorf("GenerateSyntheticData failed: %v", err)
		return fakedata.Response{}
	}
	return fakedata.Response{
		Value: resp.Value,
		Found: resp.Found,
	}
}

// buildConfig constructs the ExternalConfig to be passed to each plugin.
func buildConfig(imposterConfig *config.ImposterConfig, configs []config.Config) shared.ExternalConfig {
	var lightweight []shared.LightweightConfig
	for _, cfg := range configs {
		// Convert yaml.Node to bytes for plugin config
		var pluginConfigBytes []byte
		if cfg.PluginConfig.Kind != 0 { // Check if yaml.Node has content
			var err error
			pluginConfigBytes, err = yaml.Marshal(&cfg.PluginConfig)
			if err != nil {
				logger.Warnf("failed to marshal plugin config to bytes: %v", err)
				pluginConfigBytes = nil
			}
		}

		lightweight = append(lightweight, shared.LightweightConfig{
			ConfigDir:    cfg.ConfigDir,
			Plugin:       cfg.Plugin,
			PluginConfig: pluginConfigBytes,
			SpecFile:     cfg.SpecFile,
			WSDLFile:     cfg.WSDLFile,
		})
	}

	cfg := shared.ExternalConfig{
		Server: shared.ServerConfig{
			URL: imposterConfig.ServerUrl,
		},
		Configs: lightweight,
	}
	return cfg
}

// listRequestedPlugins returns a list of unique plugin names requested in the configuration.
func listRequestedPlugins(configs []config.Config) []string {
	var requestedPlugins []string
	for _, cfg := range configs {
		if slices.Contains(requestedPlugins, cfg.Plugin) {
			continue
		}
		requestedPlugins = append(requestedPlugins, cfg.Plugin)
	}
	return requestedPlugins
}

func getHcLogLevel() hclog.Level {
	switch logger.GetCurrentLevel() {
	case logger.TRACE:
		return hclog.Trace
	case logger.DEBUG:
		return hclog.Debug
	case logger.INFO:
		return hclog.Info
	case logger.WARN:
		return hclog.Warn
	case logger.ERROR:
		return hclog.Error
	default:
		return hclog.NoLevel
	}
}

// start starts and configures an external plugin, returning its capabilities.
func start(cfg shared.ExternalConfig, pluginName string, plg *shared.ExternalPlugin, hclogger hclog.Logger) (shared.PluginCapabilities, error) {
	logger.Debugf("loading external plugin: %s", pluginName)

	singlePlugin := map[string]goplugin.Plugin{
		pluginName: plg,
	}

	// launch the plugin process, isolating it from the parent's process
	// group where supported so it does not receive stray signals
	cmd := exec.Command(plg.FilePath)
	setPluginProcessAttr(cmd)

	client := goplugin.NewClient(&goplugin.ClientConfig{
		HandshakeConfig: handshakeConfig,
		Plugins:         singlePlugin,
		Cmd:             cmd,
		Logger:          hclogger,
	})

	// connect via RPC
	rpcClient, err := client.Client()
	if err != nil {
		return shared.PluginCapabilities{}, fmt.Errorf("error connecting to plugin %s: %v", pluginName, err)
	}

	// request the plugin
	raw, err := rpcClient.Dispense(pluginName)
	if err != nil {
		return shared.PluginCapabilities{}, fmt.Errorf("error dispensing plugin %s: %v", pluginName, err)
	}
	impl := raw.(shared.ExternalHandler)

	caps, err := impl.Configure(cfg)
	if err != nil {
		return shared.PluginCapabilities{}, fmt.Errorf("failed to configure plugin %s: %v", pluginName, err)
	}
	logger.Tracef("plugin %s capabilities: handleRequests=%v, generateSyntheticData=%v", pluginName, caps.HandleRequests, caps.GenerateSyntheticData)

	loaded = append(loaded, LoadedPlugin{
		Name:   pluginName,
		client: client,
		impl:   &impl,
	})
	return caps, nil
}

// StopExternalPlugins stops all loaded external plugins by killing their processes.
func StopExternalPlugins() {
	if !hasPlugins {
		return
	}
	for _, l := range loaded {
		logger.Debugf("unloading external plugin: %s", l.Name)
		l.client.Kill()
	}
	loaded = nil
}

// lambdaBundledPluginDir is the directory within the Lambda deployment
// package where bundled plugins are discovered.
const lambdaBundledPluginDir = "plugins"

// discoverPlugins finds the directory from which plugins are loaded.
//
// Plugins are loaded only when IMPOSTER_EXTERNAL_PLUGINS is true. The
// feature is deliberately opt-in so that a cold start performs no
// filesystem access at all when plugins are not enabled, which matters
// most on AWS Lambda where startup time is billed.
//
// The plugin directory is IMPOSTER_PLUGIN_DIR if set. When running as a
// Lambda function it otherwise defaults to the plugins directory within
// the deployment package, alongside the bootstrap binary; elsewhere it
// defaults to ~/.imposter/plugins.
func discoverPlugins() error {
	if !feature.Bool(flagExternalPluginsEnabled) {
		logger.Tracef("external plugins are disabled by environment variable %s", flagExternalPluginsEnabled.EnvVar)
		pluginMap = nil
		hasPlugins = false
		return nil
	}

	envPluginDir := os.Getenv("IMPOSTER_PLUGIN_DIR")
	switch {
	case len(envPluginDir) > 0:
		pluginDir = path.Clean(envPluginDir)
	case mode.IsLambda():
		// plugins may be bundled within the deployment package
		workDir, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("failed to get working directory: %v", err)
		}
		pluginDir = filepath.Join(workDir, lambdaBundledPluginDir)
	default:
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("failed to get user home directory: %v", err)
		}
		pluginDir = filepath.Join(homeDir, ".imposter", "plugins")
	}

	discovered, err := listPluginsInDir(pluginDir, true)
	if err != nil {
		return err
	}
	pluginMap = discovered
	hasPlugins = len(pluginMap) > 0
	return nil
}

func listPluginsInDir(dir string, checkVersionedSubDir bool) (map[string]goplugin.Plugin, error) {
	logger.Tracef("listing plugins in dir: %s", dir)
	discovered := make(map[string]goplugin.Plugin)

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("failed to read plugins in directory %s: %v", dir, err)
	}
	for _, entry := range entries {
		if entry.IsDir() {
			if !checkVersionedSubDir {
				continue
			}
			if entry.Name() != version.Version {
				logger.Tracef("skipping subdirectory %s, not matching version %s", entry.Name(), version.Version)
				continue
			}
			subdir := filepath.Join(dir, entry.Name())
			subdirPlugins, err := listPluginsInDir(subdir, false)
			if err != nil {
				return nil, err
			}
			for name, p := range subdirPlugins {
				discovered[name] = p
			}
		}

		if !strings.HasPrefix(entry.Name(), "plugin-") {
			continue
		}

		pluginName := getPluginNameFromFileName(entry.Name())
		logger.Debugf("found plugin: %s", pluginName)
		discovered[pluginName] = &shared.ExternalPlugin{FilePath: filepath.Join(dir, entry.Name())}
	}
	return discovered, nil
}

func getPluginNameFromFileName(fileName string) string {
	return strings.TrimSuffix(strings.TrimPrefix(fileName, "plugin-"), ".exe")
}

// handshakeConfigs are used to just do a basic handshake between
// a plugin and host. If the handshake fails, a user-friendly error is shown.
// This prevents users from executing bad plugins or executing a plugin
// directory. It is a UX feature, not a security feature.
var handshakeConfig = goplugin.HandshakeConfig{
	ProtocolVersion:  1,
	MagicCookieKey:   "HANDLER_PLUGIN",
	MagicCookieValue: "imposter",
}
