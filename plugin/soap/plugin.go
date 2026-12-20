package soap

import (
	"fmt"
	"path/filepath"

	"github.com/imposter-project/imposter-go/internal/config"
	wsdlparser "github.com/outofcoffee/go-wsdl-parser"
)

// PluginHandler handles SOAP requests based on WSDL configuration
type PluginHandler struct {
	config         *config.Config
	wsdlParser     wsdlparser.WSDLParser
	imposterConfig *config.ImposterConfig
	// validator validates request bodies against the WSDL schemas. It is nil
	// unless request validation is enabled in the configuration.
	validator *requestValidator
}

// NewPluginHandler creates a new SOAP handler
func NewPluginHandler(cfg *config.Config, imposterConfig *config.ImposterConfig) (*PluginHandler, error) {
	// If WSDLFile is not absolute, make it relative to configDir
	wsdlPath := cfg.WSDLFile
	if !filepath.IsAbs(wsdlPath) {
		wsdlPath = filepath.Join(cfg.ConfigDir, wsdlPath)
	}

	parser, err := wsdlparser.NewWSDLParser(wsdlPath)
	if err != nil {
		return nil, fmt.Errorf("failed to parse WSDL: %w", err)
	}

	// Augment existing config with generated interceptors based on the WSDL
	if err := augmentConfigWithWSDL(cfg, parser); err != nil {
		return nil, fmt.Errorf("failed to augment config with WSDL: %w", err)
	}

	warnIfResponseValidationConfigured(cfg)

	return &PluginHandler{
		config:         cfg,
		wsdlParser:     parser,
		imposterConfig: imposterConfig,
		validator:      newRequestValidator(cfg, parser),
	}, nil
}

func (h *PluginHandler) GetConfig() *config.Config {
	return h.config
}
