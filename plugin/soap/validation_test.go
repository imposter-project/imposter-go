package soap

import (
	"bytes"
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
	"github.com/imposter-project/imposter-go/pkg/logger"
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

// soap11Envelope wraps a body payload in a SOAP 1.1 envelope for tests.
func soap11Envelope(body string) string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<env:Envelope xmlns:env="http://schemas.xmlsoap.org/soap/envelope/">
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

func TestRequestValidator_UnqualifiedFormCaveat(t *testing.T) {
	v := newTestValidator(t, "testdata/wsdl1-soap11/service.wsdl", "fail")
	if v == nil {
		t.Fatal("expected a validator when validation is enabled")
	}

	// This fixture leaves local elements unqualified. A qualified child is
	// therefore rejected even though the global request element is qualified.
	qualified := soap12Envelope(`
        <pet:getPetByIdRequest xmlns:pet="` + testPetstoreNS + `">
            <pet:id>3</pet:id>
        </pet:getPetByIdRequest>`)
	if messages := v.validate([]byte(qualified)); len(messages) == 0 {
		t.Fatal("expected a qualified child to fail against an unqualified schema")
	}

	unqualified := soap12Envelope(`
        <pet:getPetByIdRequest xmlns:pet="` + testPetstoreNS + `">
            <id>3</id>
        </pet:getPetByIdRequest>`)
	if messages := v.validate([]byte(unqualified)); len(messages) != 0 {
		t.Errorf("expected an unqualified child to pass, got errors: %v", messages)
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

// TestRequestValidator_FailsOpenOnUnparseableBody checks that a body which is
// not well-formed XML produces no validation errors. Envelope structure is the
// parser's concern, so validation fails open rather than rejecting on an
// incomplete assessment.
func TestRequestValidator_FailsOpenOnUnparseableBody(t *testing.T) {
	v := newTestValidator(t, "testdata/validation-qualified/service.wsdl", "fail")
	if v == nil {
		t.Fatal("expected a validator when validation is enabled")
	}
	if messages := v.validate([]byte("<<<not valid xml>>>")); len(messages) != 0 {
		t.Errorf("expected an unparseable body to fail open, got errors: %v", messages)
	}
}

// TestRequestValidator_FailsOpenWhenBodyIsMissing checks that a well-formed
// document with no SOAP Body is not rejected by validation; envelope structure
// is handled elsewhere, so validation fails open.
func TestRequestValidator_FailsOpenWhenBodyIsMissing(t *testing.T) {
	v := newTestValidator(t, "testdata/validation-qualified/service.wsdl", "fail")
	if v == nil {
		t.Fatal("expected a validator when validation is enabled")
	}
	body := `<?xml version="1.0" encoding="UTF-8"?><notAnEnvelope/>`
	if messages := v.validate([]byte(body)); len(messages) != 0 {
		t.Errorf("expected a body with no SOAP Body to fail open, got errors: %v", messages)
	}
}

// TestRequestValidator_DisabledWhenSchemaCannotCompile checks that a WSDL whose
// schema cannot be compiled disables validation rather than stopping the mock.
// The fixture's request element references a type from an undeclared namespace,
// so the schema fails to load; validation must fail open and serve requests.
func TestRequestValidator_DisabledWhenSchemaCannotCompile(t *testing.T) {
	if v := newTestValidator(t, "testdata/validation-uncompilable/service.wsdl", "fail"); v != nil {
		t.Error("expected no validator when the WSDL schema cannot be compiled")
	}
}

// --- RPC/literal request validation -----------------------------------------
//
// For RPC-style operations the validator synthesises a request wrapper schema
// per operation (see buildRPCWrapperSchemas), so RPC requests are assessed
// against the WSDL rather than skipped. The negative cases below prove the
// requests are actually validated, not silently skipped.

func TestRequestValidator_RPCValidRequest(t *testing.T) {
	v := newTestValidator(t, "testdata/wsdl1-soap11-rpc/service.wsdl", "fail")
	if v == nil {
		t.Fatal("expected a validator when validation is enabled")
	}
	body := soap12Envelope(`
        <pet:getPetById xmlns:pet="` + testPetstoreNS + `">
            <pet:id>3</pet:id>
        </pet:getPetById>`)
	if messages := v.validate([]byte(body)); len(messages) != 0 {
		t.Errorf("expected a valid RPC request to pass, got errors: %v", messages)
	}
}

func TestRequestValidator_RPCMissingPart(t *testing.T) {
	v := newTestValidator(t, "testdata/wsdl1-soap11-rpc/service.wsdl", "fail")
	if v == nil {
		t.Fatal("expected a validator when validation is enabled")
	}
	// The input message has a required id part; omit it.
	body := soap12Envelope(`
        <pet:getPetById xmlns:pet="` + testPetstoreNS + `"/>`)
	if messages := v.validate([]byte(body)); len(messages) == 0 {
		t.Fatal("expected validation errors for a missing RPC message part")
	}
}

func TestRequestValidator_RPCBadDatatype(t *testing.T) {
	v := newTestValidator(t, "testdata/wsdl1-soap11-rpc/service.wsdl", "fail")
	if v == nil {
		t.Fatal("expected a validator when validation is enabled")
	}
	// id is xs:int; a non-numeric value must fail.
	body := soap12Envelope(`
        <pet:getPetById xmlns:pet="` + testPetstoreNS + `">
            <pet:id>not-a-number</pet:id>
        </pet:getPetById>`)
	if messages := v.validate([]byte(body)); len(messages) == 0 {
		t.Fatal("expected validation errors for a bad RPC datatype")
	}
}

func TestRequestValidator_RPCUnexpectedPart(t *testing.T) {
	v := newTestValidator(t, "testdata/wsdl1-soap11-rpc/service.wsdl", "fail")
	if v == nil {
		t.Fatal("expected a validator when validation is enabled")
	}
	// The input message has only the id part; an extra element must fail.
	body := soap12Envelope(`
        <pet:getPetById xmlns:pet="` + testPetstoreNS + `">
            <pet:id>3</pet:id>
            <pet:unexpected/>
        </pet:getPetById>`)
	if messages := v.validate([]byte(body)); len(messages) == 0 {
		t.Fatal("expected validation errors for an unexpected RPC message part")
	}
}

// TestRequestValidator_RPCUnknownWrapperSkipped checks that a body naming no
// known operation is skipped rather than rejected: validation only assesses
// shapes the schema declares.
func TestRequestValidator_RPCUnknownWrapperSkipped(t *testing.T) {
	v := newTestValidator(t, "testdata/wsdl1-soap11-rpc/service.wsdl", "fail")
	if v == nil {
		t.Fatal("expected a validator when validation is enabled")
	}
	body := soap12Envelope(`
        <pet:notAnOperation xmlns:pet="` + testPetstoreNS + `">
            <pet:id>3</pet:id>
        </pet:notAnOperation>`)
	if messages := v.validate([]byte(body)); len(messages) != 0 {
		t.Errorf("expected an unknown wrapper element to be skipped, got errors: %v", messages)
	}
}

func TestRequestValidator_RPCCompositeValidRequest(t *testing.T) {
	v := newTestValidator(t, "testdata/wsdl1-soap11-rpc-composite/service.wsdl", "fail")
	if v == nil {
		t.Fatal("expected a validator when validation is enabled")
	}
	// A multi-part RPC message puts every part directly under the
	// operation-named wrapper, in the order the parts are declared.
	body := soap12Envelope(`
        <pet:findPets xmlns:pet="` + testPetstoreNS + `">
            <pet:minAge>2</pet:minAge>
            <pet:species>dog</pet:species>
        </pet:findPets>`)
	if messages := v.validate([]byte(body)); len(messages) != 0 {
		t.Errorf("expected a valid multi-part RPC request to pass, got errors: %v", messages)
	}
}

// TestRequestValidator_RPCCompositeRejectsDoubleWrappedRequest checks that an
// RPC request whose parts are wrapped inside a message-name element is
// rejected: RPC puts the parts directly under the operation-named wrapper.
func TestRequestValidator_RPCCompositeRejectsDoubleWrappedRequest(t *testing.T) {
	v := newTestValidator(t, "testdata/wsdl1-soap11-rpc-composite/service.wsdl", "fail")
	if v == nil {
		t.Fatal("expected a validator when validation is enabled")
	}
	body := soap12Envelope(`
        <pet:findPets xmlns:pet="` + testPetstoreNS + `">
            <pet:findPetsRequest>
                <pet:minAge>2</pet:minAge>
                <pet:species>dog</pet:species>
            </pet:findPetsRequest>
        </pet:findPets>`)
	if messages := v.validate([]byte(body)); len(messages) == 0 {
		t.Fatal("expected validation errors for a double-wrapped RPC request")
	}
}

// TestRequestValidator_RPCElementPartRequest checks a wrapper whose part
// references a globally declared element: the wire child is the referenced
// element, not an element named after the part.
func TestRequestValidator_RPCElementPartRequest(t *testing.T) {
	v := newTestValidator(t, "testdata/wsdl1-soap11-rpc-composite/service.wsdl", "fail")
	if v == nil {
		t.Fatal("expected a validator when validation is enabled")
	}
	valid := soap12Envelope(`
        <pet:checkPet xmlns:pet="` + testPetstoreNS + `">
            <pet:petId>3</pet:petId>
        </pet:checkPet>`)
	if messages := v.validate([]byte(valid)); len(messages) != 0 {
		t.Errorf("expected a valid element-part RPC request to pass, got errors: %v", messages)
	}
	invalid := soap12Envelope(`
        <pet:checkPet xmlns:pet="` + testPetstoreNS + `">
            <pet:idRef>3</pet:idRef>
        </pet:checkPet>`)
	if messages := v.validate([]byte(invalid)); len(messages) == 0 {
		t.Fatal("expected validation errors for a part-name element where a referenced element is required")
	}
}

// TestRequestValidator_RPCEncodedBodySkipped checks that an RPC operation
// bound with an encoded body is not validated: SOAP encoding is outside XSD,
// so its requests must be served rather than assessed and rejected.
func TestRequestValidator_RPCEncodedBodySkipped(t *testing.T) {
	v := newTestValidator(t, "testdata/wsdl1-soap11-rpc-encoded/service.wsdl", "fail")
	if v == nil {
		t.Fatal("expected a validator when validation is enabled")
	}
	// Shaped like a literal request but deliberately invalid for one: the
	// operation is encoded, so it must not be assessed at all.
	body := soap12Envelope(`
        <pet:getPetById xmlns:pet="` + testPetstoreNS + `"/>`)
	if messages := v.validate([]byte(body)); len(messages) != 0 {
		t.Errorf("expected an RPC/encoded request to be skipped, got errors: %v", messages)
	}
}

func TestFormatValidationFaultMessage(t *testing.T) {
	if got := formatValidationFaultMessage(nil); got != "Request validation failed" {
		t.Errorf("expected the generic message when there are no errors, got: %q", got)
	}
	got := formatValidationFaultMessage([]string{"first problem", "second problem"})
	if want := "Request validation failed: first problem; second problem"; got != want {
		t.Errorf("formatValidationFaultMessage() = %q, want %q", got, want)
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

func TestWarnIfResponseValidationConfigured(t *testing.T) {
	var logOutput bytes.Buffer
	originalOutput, originalError := logger.GetSinks()
	logger.SetOutputSink(&logOutput)
	logger.SetErrorSink(&logOutput)
	defer func() {
		logger.SetOutputSink(originalOutput)
		logger.SetErrorSink(originalError)
	}()

	t.Run("warns when response validation is configured", func(t *testing.T) {
		logOutput.Reset()
		cfg := &config.Config{Plugin: "soap", Validation: &config.ValidationConfig{Request: "fail", Response: "fail"}}
		warnIfResponseValidationConfigured(cfg)
		if !strings.Contains(logOutput.String(), "validation.response") {
			t.Errorf("expected a warning about validation.response, got: %q", logOutput.String())
		}
	})

	t.Run("stays quiet when response validation is not configured", func(t *testing.T) {
		logOutput.Reset()
		cfg := &config.Config{Plugin: "soap", Validation: &config.ValidationConfig{Request: "fail"}}
		warnIfResponseValidationConfigured(cfg)
		if strings.Contains(logOutput.String(), "validation.response") {
			t.Errorf("expected no warning, got: %q", logOutput.String())
		}
	})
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
	return newValidationTestHandlerWithWSDL(t, behaviour, "testdata/validation-qualified/service.wsdl")
}

// newValidationTestHandlerWithWSDL builds a handler for the SOAP 1.2 petstore
// fixture with the given request-validation behaviour ("" disables it), using
// the WSDL at the given path relative to the plugin directory.
func newValidationTestHandlerWithWSDL(t *testing.T, behaviour, wsdlRelPath string) *PluginHandler {
	t.Helper()
	tempDir := t.TempDir()
	wsdl, err := os.ReadFile(wsdlRelPath)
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
	return runSOAPRequestWithContentType(t, handler, body, "application/soap+xml")
}

func runSOAPRequestWithContentType(t *testing.T, handler *PluginHandler, body, contentType string) *exchange.ResponseState {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/pets/", strings.NewReader(body))
	req.Header.Set("Content-Type", contentType)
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

	var logOutput bytes.Buffer
	originalOutput, originalError := logger.GetSinks()
	logger.SetOutputSink(&logOutput)
	logger.SetErrorSink(&logOutput)
	defer func() {
		logger.SetOutputSink(originalOutput)
		logger.SetErrorSink(originalError)
	}()

	rs := runSOAPRequest(t, handler, body)

	if rs.StatusCode == http.StatusBadRequest && strings.Contains(string(rs.Body), "Request validation failed") {
		t.Errorf("log behaviour should not reject the request, got fault: %s", string(rs.Body))
	}
	if !strings.Contains(logOutput.String(), "SOAP request validation failed") {
		t.Errorf("expected the validation error to be logged, got: %q", logOutput.String())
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

// TestSOAPHandler_ValidationRejectsInvalidRPCRequest checks that an invalid
// RPC/literal request is rejected with a SOAP fault, proving the synthesised
// RPC wrapper schema is enforced end to end.
func TestSOAPHandler_ValidationRejectsInvalidRPCRequest(t *testing.T) {
	handler := newValidationTestHandlerWithWSDL(t, "fail", "testdata/wsdl1-soap11-rpc/service.wsdl")
	body := soap12Envelope(`
        <pet:getPetById xmlns:pet="` + testPetstoreNS + `"/>`)
	rs := runSOAPRequest(t, handler, body)

	if rs.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected status %d for an invalid RPC request, got %d: %s",
			http.StatusBadRequest, rs.StatusCode, string(rs.Body))
	}
	if !strings.Contains(string(rs.Body), "Request validation failed") {
		t.Errorf("expected a validation fault, got: %s", string(rs.Body))
	}
}

// TestSOAPHandler_ValidationServesValidRPCRequest checks that a valid
// RPC/literal request is served when validation is enabled in fail mode.
func TestSOAPHandler_ValidationServesValidRPCRequest(t *testing.T) {
	handler := newValidationTestHandlerWithWSDL(t, "fail", "testdata/wsdl1-soap11-rpc/service.wsdl")
	body := soap12Envelope(`
        <pet:getPetById xmlns:pet="` + testPetstoreNS + `">
            <pet:id>3</pet:id>
        </pet:getPetById>`)
	rs := runSOAPRequest(t, handler, body)

	if rs.StatusCode == http.StatusBadRequest && strings.Contains(string(rs.Body), "Request validation failed") {
		t.Errorf("expected a valid RPC request to be served, got fault: %s", string(rs.Body))
	}
}
