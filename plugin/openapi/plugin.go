package openapi

import (
	"fmt"

	"github.com/imposter-project/imposter-go/plugin/rest"

	"github.com/imposter-project/imposter-go/internal/config"
)

// PluginHandler handles OpenAPI mock requests
type PluginHandler struct {
	config            *config.Config
	openApiParser     OpenAPIParser
	imposterConfig    *config.ImposterConfig
	restPluginHandler *rest.PluginHandler
}

// NewPluginHandler creates a new OpenAPI plugin handler
func NewPluginHandler(cfg *config.Config, imposterConfig *config.ImposterConfig) (*PluginHandler, error) {
	// Resolve spec file path (handles URL downloads if needed)
	downloadedSpec := isURL(cfg.SpecFile)
	specFile, err := resolveSpecFile(cfg.SpecFile, cfg.ConfigDir)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve OpenAPI spec file: %w", err)
	}

	opts := parserOptions{
		stripServerPath:   cfg.StripServerPath,
		downloadedSpec:    downloadedSpec,
		fileReferenceRoot: cfg.ConfigDir,
	}

	if !cfg.PluginConfig.IsZero() {
		var pluginConfig map[string]interface{}
		if err := cfg.PluginConfig.Decode(&pluginConfig); err != nil {
			return nil, fmt.Errorf("failed to unmarshal plugin config: %w", err)
		}

		if raw, ok := pluginConfig["externalBaseURL"]; ok && raw != nil {
			baseURL, ok := raw.(string)
			if !ok {
				return nil, fmt.Errorf("plugin config externalBaseURL must be a string, got %T", raw)
			}
			opts.externalReferenceBaseURL = baseURL
		}
	}

	validate := cfg.Validation != nil && (cfg.Validation.IsRequestValidationEnabled() || cfg.Validation.IsResponseValidationEnabled())
	parser, err := newOpenAPIParser(specFile, validate, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to parse OpenAPI: %w", err)
	}

	// Augment existing config with generated interceptors based on the OpenAPI spec
	if err := augmentConfigWithOpenApiSpec(cfg, parser); err != nil {
		return nil, fmt.Errorf("failed to augment config with OpenAPI spec: %w", err)
	}

	restPluginHandler, err := rest.NewPluginHandler(cfg, imposterConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create REST plugin handler: %w", err)
	}

	return &PluginHandler{
		config:            cfg,
		openApiParser:     parser,
		imposterConfig:    imposterConfig,
		restPluginHandler: restPluginHandler,
	}, nil
}

// GetConfig returns the plugin configuration
func (h *PluginHandler) GetConfig() *config.Config {
	return h.config
}
