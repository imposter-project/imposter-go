package config

import (
	"fmt"
	"io"
	"os"
	urlpath "path"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"

	"github.com/imposter-project/imposter-go/pkg/feature"
	"github.com/imposter-project/imposter-go/pkg/logger"

	"gopkg.in/yaml.v3"
)

var (
	flagConfigScanRecursive = feature.Register(feature.Flag{
		Name:        "config.scanRecursive",
		EnvVar:      "IMPOSTER_CONFIG_SCAN_RECURSIVE",
		Default:     false,
		Description: "Scan the config directory recursively for config files.",
	})
	flagConfigAutoBasePath = feature.Register(feature.Flag{
		Name:        "config.autoBasePath",
		EnvVar:      "IMPOSTER_AUTO_BASE_PATH",
		Default:     false,
		Description: "Automatically derive a resource basePath from the config file's relative directory.",
	})
)

// LoadImposterConfig loads configurations from environment variables
func LoadImposterConfig() *ImposterConfig {
	port := os.Getenv("IMPOSTER_PORT")
	if port == "" {
		port = "8080" // Default port
	}

	tlsCertFile := os.Getenv("IMPOSTER_TLS_CERT_FILE")
	tlsKeyFile := os.Getenv("IMPOSTER_TLS_KEY_FILE")

	// Warn if only one TLS file is set
	if (tlsCertFile != "") != (tlsKeyFile != "") {
		logger.Warnf("both IMPOSTER_TLS_CERT_FILE and IMPOSTER_TLS_KEY_FILE must be set for TLS; ignoring partial config")
		tlsCertFile = ""
		tlsKeyFile = ""
	}

	tlsEnabled := tlsCertFile != "" && tlsKeyFile != ""

	// HTTP/2 is enabled by default; set IMPOSTER_HTTP2_ENABLED=false to serve HTTP/1.1 only.
	http2Enabled := !strings.EqualFold(os.Getenv("IMPOSTER_HTTP2_ENABLED"), "false")

	serverUrl := os.Getenv("IMPOSTER_SERVER_URL")
	if serverUrl == "" {
		var hostSuffix string
		if port != "80" && port != "443" {
			hostSuffix = fmt.Sprintf(":%s", port)
		}
		scheme := "http"
		if tlsEnabled {
			scheme = "https"
		}
		serverUrl = fmt.Sprintf("%s://localhost%s", scheme, hostSuffix)
	}

	return &ImposterConfig{
		LegacyConfigSupported: isLegacyConfigEnabled(),
		ServerPort:            port,
		ServerUrl:             serverUrl,
		TLSCertFile:           tlsCertFile,
		TLSKeyFile:            tlsKeyFile,
		HTTP2Enabled:          http2Enabled,
	}
}

// LoadConfig loads all config files in the specified directory
func LoadConfig(configDir string, imposterConfig *ImposterConfig) ([]Config, error) {
	logger.Debugf("loading config files from %s", configDir)
	var configs []Config

	scanRecursive := feature.Bool(flagConfigScanRecursive)
	autoBasePath := feature.Bool(flagConfigAutoBasePath)

	ignorePaths := loadIgnorePaths(configDir)

	err := filepath.Walk(configDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip ignored paths
		if shouldIgnorePath(path, ignorePaths) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		// Skip subdirectories if not scanning recursively
		if info.IsDir() && info.Name() != filepath.Base(configDir) && !scanRecursive {
			return filepath.SkipDir
		}

		if !info.IsDir() && (strings.HasSuffix(info.Name(), "-config.json") || strings.HasSuffix(info.Name(), "-config.yaml") || strings.HasSuffix(info.Name(), "-config.yml")) {
			logger.Infof("loading config file: %s", path)
			fileConfigs, err := parseConfig(path, imposterConfig)
			if err != nil {
				return err
			}

			// Process each config from the file (support for multiple YAML documents)
			for _, fileConfig := range fileConfigs {
				// Record the original config directory
				fileConfig.ConfigDir = configDir

				// Set basePath if autoBasePath is enabled
				if autoBasePath && fileConfig.BasePath == "" {
					baseDir := filepath.Dir(path)
					relDir, err := filepath.Rel(configDir, baseDir)
					if err != nil {
						return err
					}
					if relDir != "." {
						// Convert OS-specific path separators to forward slashes for URL paths
						urlPath := strings.ReplaceAll(relDir, "\\", "/")
						fileConfig.BasePath = "/" + urlPath
					}
				}

				// Prefix referenced files with relative directory if in a subdirectory
				baseDir := filepath.Dir(path)
				relDir, err := filepath.Rel(configDir, baseDir)
				if err != nil {
					return err
				}

				for i := range fileConfig.Resources {
					res := &fileConfig.Resources[i]
					prefixResponseFiles(res.Response, relDir)
					for j := range res.Responses {
						prefixResponseFiles(&res.Responses[j], relDir)
					}
					// Prefix paths with basePath
					if fileConfig.BasePath != "" {
						res.Path = urlpath.Join(fileConfig.BasePath, res.Path)
					}

					prefixStepFiles(res.Steps, relDir)
					prefixScheduleFiles(res.Schedule, relDir)
				}

				// Prefix files referenced by top-level schedules
				prefixScheduleFiles(fileConfig.Schedules, relDir)

				// Prefix interceptor paths with basePath, mirroring resources.
				// An interceptor without a path matches all requests, so only
				// prefix the base path when a path is actually configured.
				if fileConfig.BasePath != "" {
					for i := range fileConfig.Interceptors {
						if fileConfig.Interceptors[i].Path != "" {
							fileConfig.Interceptors[i].Path = urlpath.Join(fileConfig.BasePath, fileConfig.Interceptors[i].Path)
						}
					}
				}

				if fileConfig.Plugin == "openapi" {
					// Resolve OpenAPI spec path relative to config file
					if fileConfig.SpecFile != "" && !filepath.IsAbs(fileConfig.SpecFile) {
						fileConfig.SpecFile = filepath.Join(relDir, fileConfig.SpecFile)
					}
				} else if fileConfig.Plugin == "soap" {
					// Resolve WSDL file path relative to config file
					if fileConfig.WSDLFile != "" && !filepath.IsAbs(fileConfig.WSDLFile) {
						fileConfig.WSDLFile = filepath.Join(relDir, fileConfig.WSDLFile)
					}
				}

				if fileConfig.System != nil {
					// Resolve preload file paths relative to config file
					for storeName := range fileConfig.System.Stores {
						store := fileConfig.System.Stores[storeName]
						if store.PreloadFile != "" && !filepath.IsAbs(store.PreloadFile) {
							store.PreloadFile = filepath.Join(relDir, store.PreloadFile)
						}
						fileConfig.System.Stores[storeName] = store
					}
				}

				configs = append(configs, fileConfig)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return coalesceWebSocketConfigs(configs)
}

// coalesceWebSocketConfigs merges every 'websocket' config into a single
// config, preserving the position of the first one and leaving all other
// plugins untouched. It returns an error when their root security policies
// differ, because one merged config cannot preserve each origin's policy.
//
// A websocket connection is multiplexed over one long-lived connection owned by
// a single plugin instance: the first plugin whose path matches the upgrade
// handles every subsequent message using only its own resources. Without this
// merge, splitting websocket mocks across several '*-config.yaml' files would
// silently drop all but the first file's resources (and its 'on: open'
// schedule). Merging is safe because, by this point, the loader has already
// rewritten each resource's referenced files relative to the shared root
// ConfigDir, so resources from different files resolve correctly. Root security
// policies must be absent or identical so the first config's policy applies
// equivalently to every merged resource.
func coalesceWebSocketConfigs(configs []Config) ([]Config, error) {
	firstIdx := -1
	var result []Config
	for i := range configs {
		cfg := configs[i]
		if cfg.Plugin != "websocket" {
			result = append(result, cfg)
			continue
		}
		if firstIdx == -1 {
			firstIdx = len(result)
			result = append(result, cfg)
			continue
		}
		base := &result[firstIdx]
		if !reflect.DeepEqual(base.Security, cfg.Security) {
			return nil, fmt.Errorf("cannot merge websocket configurations with different root security policies")
		}
		base.Resources = append(base.Resources, cfg.Resources...)
		base.Interceptors = append(base.Interceptors, cfg.Interceptors...)
		base.Schedules = append(base.Schedules, cfg.Schedules...)
		mergeSystem(base, cfg.System)
	}
	return result, nil
}

// mergeSystem folds an additional config's System block - its preloaded stores
// and XML namespaces - into the base config.
//
// The System block is a general, server-wide feature, not websocket-specific:
// store names share one global namespace, store.PreloadStores preloads the
// stores of every loaded config at startup, and XML namespaces are read per
// config for XPath matching (see pipeline.go and the soap handler). Those
// consumers all iterate the config list returned by LoadConfig. Because
// coalescing removes the other websocket configs from that list, their System
// entries have to be carried onto the surviving config - otherwise their stores
// would silently never preload and their namespaces would be missing from
// XPath matchers on the merged connection.
func mergeSystem(base *Config, extra *System) {
	if extra == nil {
		return
	}
	if base.System == nil {
		base.System = extra
		return
	}
	for name, def := range extra.Stores {
		if base.System.Stores == nil {
			base.System.Stores = make(map[string]StoreDefinition)
		}
		base.System.Stores[name] = def
	}
	for prefix, uri := range extra.XMLNamespaces {
		if base.System.XMLNamespaces == nil {
			base.System.XMLNamespaces = make(map[string]string)
		}
		base.System.XMLNamespaces[prefix] = uri
	}
}

// loadIgnorePaths loads ignore paths from .imposterignore file or uses default ignore paths
func loadIgnorePaths(configDir string) []string {
	defaultIgnorePaths := []string{".git", ".idea", ".svn", "node_modules"}
	ignoreFilePath := filepath.Join(configDir, ".imposterignore")

	if _, err := os.Stat(ignoreFilePath); os.IsNotExist(err) {
		return defaultIgnorePaths
	}

	data, err := os.ReadFile(ignoreFilePath)
	if err != nil {
		logger.Warnf("failed to read .imposterignore file: %v", err)
		return defaultIgnorePaths
	}

	lines := strings.Split(string(data), "\n")
	var ignorePaths []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "#") {
			ignorePaths = append(ignorePaths, line)
		}
	}

	return ignorePaths
}

// shouldIgnorePath checks if a path should be ignored based on the ignore paths
func shouldIgnorePath(path string, ignorePaths []string) bool {
	for _, ignorePath := range ignorePaths {
		if strings.Contains(path, ignorePath) {
			return true
		}
	}
	return false
}

// parseConfig loads and parses a YAML configuration file, supporting multiple YAML documents
func parseConfig(path string, imposterConfig *ImposterConfig) ([]Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	// Substitute environment variables
	data = []byte(substituteEnvVars(string(data)))

	// Substitute config-level variables defined in the top-level `vars` section
	data = []byte(substituteConfigVars(string(data), path))

	var configs []Config

	// Transform legacy config if legacy support is enabled
	if imposterConfig.LegacyConfigSupported {
		logger.Debugf("legacy config support enabled for %s, attempting transformation...", path)
		cfg, err := transformLegacyConfig(data)
		if err != nil {
			return nil, fmt.Errorf("failed to transform legacy config: %w", err)
		}
		configs = append(configs, *cfg)
	} else {
		// Parse as current format - support multiple YAML documents
		configs, err = parseMultipleYAMLDocuments(data)
		if err != nil {
			return nil, fmt.Errorf("failed to parse YAML documents: %w", err)
		}
	}

	return configs, nil
}

// parseMultipleYAMLDocuments parses multiple YAML documents from a single file
func parseMultipleYAMLDocuments(data []byte) ([]Config, error) {
	var configs []Config

	// Use yaml.NewDecoder to parse multiple documents
	decoder := yaml.NewDecoder(strings.NewReader(string(data)))

	for {
		var cfg Config
		if err := decoder.Decode(&cfg); err != nil {
			if err == io.EOF {
				break // End of file reached
			}
			return nil, fmt.Errorf("failed to decode YAML document: %w", err)
		}
		configs = append(configs, cfg)
	}

	// If no documents were found, return empty slice
	if len(configs) == 0 {
		return nil, fmt.Errorf("no valid YAML documents found")
	}

	return configs, nil
}

var configVarRefRegex = regexp.MustCompile(`\$\{var\.([A-Za-z0-9_]+)(:-([^}]*))?\}`)

// extractConfigVars reads the top-level `vars` section from every YAML document
// in the file and merges them into a single key-value map. Later documents take
// precedence over earlier ones for overlapping keys.
func extractConfigVars(data []byte) map[string]string {
	vars := make(map[string]string)

	type varsOnly struct {
		Vars map[string]string `yaml:"vars"`
	}

	decoder := yaml.NewDecoder(strings.NewReader(string(data)))
	for {
		var doc varsOnly
		if err := decoder.Decode(&doc); err != nil {
			break
		}
		for k, v := range doc.Vars {
			vars[k] = v
		}
	}
	return vars
}

// substituteConfigVars replaces ${var.NAME} and ${var.NAME:-default} references
// with values from the top-level `vars` section, resolved at config parse time.
// Undefined references without a default are left intact and a warning is logged.
func substituteConfigVars(content string, path string) string {
	vars := extractConfigVars([]byte(content))

	return configVarRefRegex.ReplaceAllStringFunc(content, func(match string) string {
		groups := configVarRefRegex.FindStringSubmatch(match)
		name := groups[1]
		if value, exists := vars[name]; exists {
			return value
		}
		if groups[2] != "" {
			return groups[3]
		}
		logger.Warnf("undefined config variable ${var.%s} referenced in %s", name, path)
		return match
	})
}

// substituteEnvVars replaces ${env.VAR} and ${env.VAR:-default} with environment variable values
func substituteEnvVars(content string) string {
	re := regexp.MustCompile(`\$\{env\.([A-Z0-9_]+)(:-([^}]+))?\}`)
	return re.ReplaceAllStringFunc(content, func(match string) string {
		groups := re.FindStringSubmatch(match)
		envVar := groups[1]
		defaultValue := groups[3]
		if value, exists := os.LookupEnv(envVar); exists {
			return value
		}
		return defaultValue
	})
}
