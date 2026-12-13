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
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestSOAPHandler_RootSecurity verifies that root-level security conditions
// are enforced for SOAP requests.
func TestSOAPHandler_RootSecurity(t *testing.T) {
	cfg := &config.Config{
		Plugin:   "soap",
		WSDLFile: filepath.Join("testdata", "wsdl2-soap12/service.wsdl"),
		Security: &config.SecurityConfig{
			Default: "Deny",
			Conditions: []config.SecurityCondition{
				{
					Effect: "Permit",
					RequestHeaders: map[string]config.MatcherUnmarshaler{
						"X-Key": {Matcher: config.StringMatcher("secret")},
					},
				},
			},
		},
	}
	handler, err := NewPluginHandler(cfg, &config.ImposterConfig{})
	require.NoError(t, err)

	soapRequest := `<?xml version="1.0" encoding="UTF-8"?>
<env:Envelope xmlns:env="http://www.w3.org/2003/05/soap-envelope">
   <env:Body>
      <getPetById xmlns="urn:com:example:petstore">
         <id>3</id>
      </getPetById>
   </env:Body>
</env:Envelope>`

	handle := func(headers map[string]string) *exchange.ResponseState {
		req := httptest.NewRequest(http.MethodPost, "/pets/", strings.NewReader(soapRequest))
		req.Header.Set("Content-Type", "application/soap+xml")
		req.Header.Set("SOAPAction", "getPetById")
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		responseState := response.NewResponseState()
		exch := exchange.NewExchange(req, []byte(soapRequest), store.NewRequestStore(), responseState)
		handler.HandleRequest(exch, response.NewProcessor(&config.ImposterConfig{}, "."))
		return responseState
	}

	rs := handle(nil)
	assert.True(t, rs.Handled)
	assert.Equal(t, http.StatusUnauthorized, rs.StatusCode)

	rs = handle(map[string]string{"X-Key": "secret"})
	assert.True(t, rs.Handled)
	assert.Equal(t, http.StatusOK, rs.StatusCode)
	assert.Contains(t, string(rs.Body), "getPetByIdResponse")
}
