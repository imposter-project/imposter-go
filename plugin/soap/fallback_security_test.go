package soap

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/imposter-project/imposter-go/internal/config"
	"github.com/imposter-project/imposter-go/internal/exchange"
	"github.com/imposter-project/imposter-go/internal/response"
	"github.com/imposter-project/imposter-go/internal/store"
	"github.com/stretchr/testify/require"
)

func TestSOAPHandler_GeneratedFallbackDoesNotBypassResourceSecurity(t *testing.T) {
	const soapRequest = `<?xml version="1.0" encoding="UTF-8"?>
<env:Envelope xmlns:env="http://www.w3.org/2003/05/soap-envelope">
   <env:Body>
      <getPetById xmlns="urn:com:example:petstore">
         <id>3</id>
      </getPetById>
   </env:Body>
</env:Envelope>`

	tests := []struct {
		name         string
		resourcePath string
	}{
		{name: "parameter path", resourcePath: "/{id}"},
		{name: "wildcard path", resourcePath: "/*"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{
				Plugin:   "soap",
				WSDLFile: filepath.Join("testdata", "wsdl2-soap12", "service.wsdl"),
				Resources: []config.Resource{
					{
						BaseResource: config.BaseResource{
							RequestMatcher: config.RequestMatcher{Path: tt.resourcePath},
						},
						Security: &config.SecurityConfig{Default: "Deny"},
					},
				},
			}
			handler, err := NewPluginHandler(cfg, &config.ImposterConfig{})
			require.NoError(t, err)

			req := httptest.NewRequest(http.MethodPost, "/pets/", strings.NewReader(soapRequest))
			req.Header.Set("Content-Type", "application/soap+xml")
			req.Header.Set("SOAPAction", "getPetById")
			responseState := response.NewResponseState()
			exch := exchange.NewExchange(req, []byte(soapRequest), store.NewRequestStore(), responseState)
			handler.HandleRequest(exch, response.NewProcessor(&config.ImposterConfig{}, "."))

			require.True(t, responseState.Handled)
			require.Equal(t, http.StatusUnauthorized, responseState.StatusCode)
			require.Equal(t, "Unauthorised", string(responseState.Body))
			require.Equal(t, "text/plain", responseState.Headers["Content-Type"])
			require.NotContains(t, string(responseState.Body), "getPetByIdResponse")
		})
	}
}
