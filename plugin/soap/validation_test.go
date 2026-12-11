package soap

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/imposter-project/imposter-go/internal/config"
	"github.com/imposter-project/imposter-go/internal/exchange"
	"github.com/imposter-project/imposter-go/internal/response"
	"github.com/imposter-project/imposter-go/internal/store"
	wsdlparser "github.com/outofcoffee/go-wsdl-parser"
)

const testPetstoreNS = "urn:com:example:petstore"

// soap12Envelope wraps a body payload in a SOAP 1.2 envelope for tests.
func soap12Envelope(body string) string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<env:Envelope xmlns:env="http://www.w3.org/2003/05/soap-envelope">
    <env:Header/>
    <env:Body>` + body + `
    </env:Body>
</env:Envelope>`
}

// newTestValidator builds a request validator from a testdata WSDL with the
// given request-validation behaviour ("" disables validation).
func newTestValidator(t *testing.T, wsdlRelPath string, behaviour string) *requestValidator {
	t.Helper()
	parser := newTestParser(t, wsdlRelPath)
	cfg := &config.Config{Plugin: "soap"}
	if behaviour != "" {
		cfg.Validation = &config.ValidationConfig{Request: behaviour}
	}
	return newRequestValidator(cfg, parser)
}

// newTestParser parses the WSDL at the given path, which is resolved relative to
// the plugin/soap package directory. The parser extracts schemas into its own
// temporary directory, so the source WSDL is only ever read, never modified.
func newTestParser(t *testing.T, wsdlPath string) wsdlparser.WSDLParser {
	t.Helper()
	parser, err := wsdlparser.NewWSDLParser(wsdlPath)
	if err != nil {
		t.Fatal(err)
	}
	return parser
}

func TestRequestValidator_ValidRequest(t *testing.T) {
	v := newTestValidator(t, "testdata/validation-qualified/service.wsdl", "fail")
	if v == nil {
		t.Fatal("expected a validator when validation is enabled")
	}
	body := soap12Envelope(`
        <pet:getPetByIdRequest xmlns:pet="` + testPetstoreNS + `">
            <pet:id>3</pet:id>
        </pet:getPetByIdRequest>`)
	if messages := v.validate([]byte(body)); len(messages) != 0 {
		t.Errorf("expected valid request to pass, got errors: %v", messages)
	}
}

func TestRequestValidator_MissingRequiredElement(t *testing.T) {
	v := newTestValidator(t, "testdata/validation-qualified/service.wsdl", "fail")
	if v == nil {
		t.Fatal("expected a validator when validation is enabled")
	}
	// getPetByIdRequest requires an id child; omit it.
	body := soap12Envelope(`
        <pet:getPetByIdRequest xmlns:pet="` + testPetstoreNS + `"/>`)
	messages := v.validate([]byte(body))
	if len(messages) == 0 {
		t.Fatal("expected validation errors for a missing required element")
	}
}

func TestRequestValidator_BadDatatype(t *testing.T) {
	v := newTestValidator(t, "testdata/validation-qualified/service.wsdl", "fail")
	if v == nil {
		t.Fatal("expected a validator when validation is enabled")
	}
	// id is xs:int; a non-numeric value must fail.
	body := soap12Envelope(`
        <pet:getPetByIdRequest xmlns:pet="` + testPetstoreNS + `">
            <pet:id>not-a-number</pet:id>
        </pet:getPetByIdRequest>`)
	messages := v.validate([]byte(body))
	if len(messages) == 0 {
		t.Fatal("expected validation errors for a bad datatype")
	}
}

func TestRequestValidator_UnexpectedElement(t *testing.T) {
	v := newTestValidator(t, "testdata/validation-qualified/service.wsdl", "fail")
	if v == nil {
		t.Fatal("expected a validator when validation is enabled")
	}
	// getPetByIdRequest admits only id; an extra element must fail.
	body := soap12Envelope(`
        <pet:getPetByIdRequest xmlns:pet="` + testPetstoreNS + `">
            <pet:id>3</pet:id>
            <pet:unexpected/>
        </pet:getPetByIdRequest>`)
	messages := v.validate([]byte(body))
	if len(messages) == 0 {
		t.Fatal("expected validation errors for an unexpected element")
	}
}

func TestRequestValidator_SkipsUndeclaredElement(t *testing.T) {
	v := newTestValidator(t, "testdata/validation-qualified/service.wsdl", "fail")
	if v == nil {
		t.Fatal("expected a validator when validation is enabled")
	}
	// An RPC-style body carries an operation-named wrapper that is not a
	// declared global element. Validation must skip it rather than reject it.
	body := soap12Envelope(`
        <pet:getPetById xmlns:pet="` + testPetstoreNS + `">
            <pet:id>3</pet:id>
        </pet:getPetById>`)
	if messages := v.validate([]byte(body)); len(messages) != 0 {
		t.Errorf("expected an undeclared element to be skipped, got errors: %v", messages)
	}
}

func TestRequestValidator_DisabledWhenNotEnabled(t *testing.T) {
	if v := newTestValidator(t, "testdata/validation-qualified/service.wsdl", ""); v != nil {
		t.Error("expected no validator when validation is not configured")
	}
}

func TestResponseValidationUnsupported(t *testing.T) {
	cases := []struct {
		name       string
		validation *config.ValidationConfig
		want       bool
	}{
		{"no validation block", nil, false},
		{"request only", &config.ValidationConfig{Request: "fail"}, false},
		{"response ignore", &config.ValidationConfig{Response: "ignore"}, false},
		{"response false", &config.ValidationConfig{Response: false}, false},
		{"response fail", &config.ValidationConfig{Response: "fail"}, true},
		{"response log", &config.ValidationConfig{Response: "log"}, true},
		{"response true", &config.ValidationConfig{Response: true}, true},
		{"request and response", &config.ValidationConfig{Request: "fail", Response: "log"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &config.Config{Plugin: "soap", Validation: tc.validation}
			if got := responseValidationUnsupported(cfg); got != tc.want {
				t.Errorf("responseValidationUnsupported() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestRequestValidator_Wsdl11ExtractionArtefactsAreCleaned(t *testing.T) {
	// The wsdl1-soap12 example is a WSDL 1.1 document whose inline schema the
	// parser extracts with a stray name attribute and a self-namespace import.
	// Validation must still compile a schema from it.
	v := newTestValidator(t, filepath.Join("..", "..", "examples", "soap", "wsdl1-soap12", "service.wsdl"), "fail")
	if v == nil {
		t.Fatal("expected a validator: WSDL 1.1 extraction artefacts should be cleaned and the schema compiled")
	}
}

// TestSoapExamplesAreValidationReady checks that each SOAP example's schema is
// consistent with the documented requests (which use qualified child elements),
// so enabling request validation on an example does not reject its own samples.
func TestSoapExamplesAreValidationReady(t *testing.T) {
	body := soap12Envelope(`
        <getPetByIdRequest xmlns="urn:com:example:petstore">
            <id>3</id>
        </getPetByIdRequest>`)

	cases := []struct {
		wsdlPath string
	}{
		{filepath.Join("..", "..", "examples", "soap", "simple", "petstore.wsdl")},
		{filepath.Join("..", "..", "examples", "soap", "fault-example", "petstore.wsdl")},
		{filepath.Join("..", "..", "examples", "soap", "interceptor-example", "petstore.wsdl")},
		{filepath.Join("..", "..", "examples", "soap", "wsdl1-soap12", "service.wsdl")},
	}

	for _, tc := range cases {
		t.Run(filepath.Base(filepath.Dir(tc.wsdlPath)), func(t *testing.T) {
			v := newTestValidator(t, tc.wsdlPath, "fail")
			if v == nil {
				t.Fatalf("expected a validator for %s", tc.wsdlPath)
			}
			if messages := v.validate([]byte(body)); len(messages) != 0 {
				t.Errorf("expected the documented request to validate, got: %v", messages)
			}
		})
	}
}

// --- End-to-end handler behaviour -----------------------------------------

func newValidationTestHandler(t *testing.T, behaviour string) *PluginHandler {
	t.Helper()
	tempDir := t.TempDir()
	wsdl, err := os.ReadFile(filepath.Join("testdata", "validation-qualified", "service.wsdl"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tempDir, "service.wsdl"), wsdl, 0644); err != nil {
		t.Fatal(err)
	}

	cfg := &config.Config{
		Plugin:    "soap",
		WSDLFile:  filepath.Join(tempDir, "service.wsdl"),
		ConfigDir: tempDir,
		System: &config.System{
			XMLNamespaces: map[string]string{"pet": testPetstoreNS},
		},
		Resources: []config.Resource{
			{
				BaseResource: config.BaseResource{
					RequestMatcher: config.RequestMatcher{
						Path:       "/pets/",
						Operation:  "getPetById",
						SOAPAction: "getPetById",
					},
					Response: &config.Response{
						StatusCode: http.StatusOK,
						Content: soap12Envelope(`
        <pet:getPetByIdResponse xmlns:pet="` + testPetstoreNS + `">
            <pet:id>3</pet:id>
            <pet:name>Test Pet</pet:name>
        </pet:getPetByIdResponse>`),
					},
				},
			},
		},
	}
	if behaviour != "" {
		cfg.Validation = &config.ValidationConfig{Request: behaviour}
	}

	handler, err := NewPluginHandler(cfg, &config.ImposterConfig{})
	if err != nil {
		t.Fatal(err)
	}
	return handler
}

func runSOAPRequest(t *testing.T, handler *PluginHandler, body string) *exchange.ResponseState {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/pets/", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/soap+xml")
	req.Header.Set("SOAPAction", "getPetById")

	requestStore := store.NewRequestStore()
	responseState := response.NewResponseState()
	respProc := response.NewProcessor(&config.ImposterConfig{}, t.TempDir())
	exch := exchange.NewExchange(req, []byte(body), requestStore, responseState)

	handler.HandleRequest(exch, respProc)
	return responseState
}

func TestSOAPHandler_ValidationFailRejectsInvalidRequest(t *testing.T) {
	handler := newValidationTestHandler(t, "fail")
	body := soap12Envelope(`
        <pet:getPetByIdRequest xmlns:pet="` + testPetstoreNS + `"/>`)
	rs := runSOAPRequest(t, handler, body)

	if !rs.Handled {
		t.Fatal("expected the request to be handled")
	}
	if rs.StatusCode != http.StatusBadRequest {
		t.Errorf("expected status 400 for an invalid request, got %d", rs.StatusCode)
	}
	if !strings.Contains(string(rs.Body), "Request validation failed") {
		t.Errorf("expected a validation fault message, got: %s", string(rs.Body))
	}
}

func TestSOAPHandler_ValidationFailAcceptsValidRequest(t *testing.T) {
	handler := newValidationTestHandler(t, "fail")
	body := soap12Envelope(`
        <pet:getPetByIdRequest xmlns:pet="` + testPetstoreNS + `">
            <pet:id>3</pet:id>
        </pet:getPetByIdRequest>`)
	rs := runSOAPRequest(t, handler, body)

	if rs.StatusCode != http.StatusOK {
		t.Errorf("expected status 200 for a valid request, got %d (body: %s)", rs.StatusCode, string(rs.Body))
	}
}

func TestSOAPHandler_ValidationLogContinuesOnInvalidRequest(t *testing.T) {
	handler := newValidationTestHandler(t, "log")
	body := soap12Envelope(`
        <pet:getPetByIdRequest xmlns:pet="` + testPetstoreNS + `"/>`)
	rs := runSOAPRequest(t, handler, body)

	if rs.StatusCode == http.StatusBadRequest && strings.Contains(string(rs.Body), "Request validation failed") {
		t.Errorf("log behaviour should not reject the request, got fault: %s", string(rs.Body))
	}
}

func TestSOAPHandler_NoValidationServesInvalidRequest(t *testing.T) {
	handler := newValidationTestHandler(t, "")
	body := soap12Envelope(`
        <pet:getPetByIdRequest xmlns:pet="` + testPetstoreNS + `"/>`)
	rs := runSOAPRequest(t, handler, body)

	if rs.StatusCode == http.StatusBadRequest && strings.Contains(string(rs.Body), "Request validation failed") {
		t.Errorf("without validation the request should be served, got fault: %s", string(rs.Body))
	}
}
