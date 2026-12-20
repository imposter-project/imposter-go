package soap

import (
	"encoding/xml"
	"net/http"
	"strings"
	"testing"

	"github.com/antchfx/xmlquery"
	"github.com/imposter-project/imposter-go/internal/config"
	"github.com/imposter-project/imposter-go/internal/response"
	wsdlmsg "github.com/outofcoffee/go-wsdl-parser/wsdlmsg"
)

func TestBuildSOAPFaultEscapesMessageOnceAndWrapsDetail(t *testing.T) {
	const (
		message = "bad <id> & value"
		detail  = `<tns:fault xmlns:tns="urn:com:example:petstore"><tns:code>invalid</tns:code></tns:fault>`
	)

	tests := []struct {
		name         string
		version      SOAPVersion
		envNamespace string
		messagePath  string
		detailTag    string
	}{
		{
			name:         "SOAP 1.1",
			version:      SOAP11,
			envNamespace: SOAP11EnvNamespace,
			messagePath:  "//*[local-name()='faultstring']",
			detailTag:    "<detail>",
		},
		{
			name:         "SOAP 1.2",
			version:      SOAP12,
			envNamespace: SOAP12RecEnvNamespace,
			messagePath:  "//*[local-name()='Text']",
			detailTag:    "<env:Detail>",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fault := buildSOAPFault(tc.version, tc.envNamespace, message, detail)
			doc := mustParseXML(t, fault)

			messageNode := xmlquery.FindOne(doc, tc.messagePath)
			if messageNode == nil {
				t.Fatalf("no fault message found in: %s", fault)
			}
			if got := messageNode.InnerText(); got != message {
				t.Errorf("fault message = %q, want %q (escaping must happen exactly once)", got, message)
			}
			if !strings.Contains(fault, tc.detailTag) {
				t.Errorf("expected detail wrapper %s in: %s", tc.detailTag, fault)
			}
			if !strings.Contains(fault, "<tns:fault") {
				t.Errorf("expected declared fault detail in: %s", fault)
			}
		})
	}
}

func TestGenerateFaultDetailUsesDeclaredElement(t *testing.T) {
	tests := []struct {
		name     string
		wsdlPath string
		opName   string
		rootName string
	}{
		{
			name:     "document literal SOAP 1.2",
			wsdlPath: "testdata/validation-qualified/service.wsdl",
			opName:   "getPetById",
			rootName: "fault",
		},
		{
			name:     "document literal SOAP 1.1",
			wsdlPath: "testdata/wsdl1-soap11/service.wsdl",
			opName:   "getPetById",
			rootName: "fault",
		},
		{
			name:     "RPC element fault",
			wsdlPath: "testdata/wsdl1-soap11-rpc-fault/service.wsdl",
			opName:   "getPetById",
			rootName: "rpcFault",
		},
		{
			name:     "RPC type fault",
			wsdlPath: "testdata/wsdl1-soap11-rpc-fault/service.wsdl",
			opName:   "getPetByName",
			rootName: "fault",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			parser := newTestParser(t, tc.wsdlPath)
			handler := &PluginHandler{wsdlParser: parser}
			op := parser.GetOperation(tc.opName)
			if op == nil {
				t.Fatalf("operation %q not found", tc.opName)
			}

			detail, err := handler.generateFaultDetail(op)
			if err != nil {
				t.Fatalf("generate fault detail: %v", err)
			}
			if detail == "" {
				t.Fatal("expected declared fault detail")
			}
			doc := mustParseXML(t, detail)
			root := doc.SelectElement("*")
			if root == nil {
				t.Fatalf("fault detail has no root element: %s", detail)
			}
			rootLocalName := root.Data
			if colon := strings.LastIndex(rootLocalName, ":"); colon >= 0 {
				rootLocalName = rootLocalName[colon+1:]
			}
			if rootLocalName != tc.rootName {
				t.Errorf("fault detail root = %q, want local name %q; detail: %s", root.Data, tc.rootName, detail)
			}
			if strings.Contains(detail, tc.opName) {
				t.Errorf("fault detail must not use the RPC operation wrapper %q: %s", tc.opName, detail)
			}
		})
	}
}

func TestGenerateExampleXMLRPCResponseRetainsResponseWrapper(t *testing.T) {
	parser := newTestParser(t, "testdata/wsdl1-soap11-rpc-fault/service.wsdl")
	op := parser.GetOperation("getPetById")
	if op == nil {
		t.Fatal("getPetById operation not found")
	}

	example, err := generateExampleXML(op, op.Output, parser.GetSchemaSystem(), parser.GetTargetNamespace(), true)
	if err != nil {
		t.Fatalf("generate RPC response example: %v", err)
	}
	if !strings.Contains(example, "getPetByIdResponse") {
		t.Errorf("expected the RPC response wrapper, got: %s", example)
	}
}

func TestGenerateSoapFaultPreservesConfiguredContentAndFile(t *testing.T) {
	body := &MessageBodyHolder{EnvNamespace: SOAP12RecEnvNamespace}
	delay := config.Delay{Exact: 25, Min: 5, Max: 50}
	tests := []struct {
		name        string
		response    config.Response
		wantStatus  int
		wantContent string
		wantFile    string
	}{
		{
			name: "configured content",
			response: config.Response{
				StatusCode: http.StatusBadRequest,
				Content:    "<configured-fault/>",
				Delay:      delay,
				Fail:       "stop",
			},
			wantStatus:  http.StatusBadRequest,
			wantContent: "<configured-fault/>",
		},
		{
			name: "configured file",
			response: config.Response{
				StatusCode: http.StatusInternalServerError,
				File:       "fault.xml",
				Delay:      delay,
				Fail:       "stop",
			},
			wantStatus: http.StatusInternalServerError,
			wantFile:   "fault.xml",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			handler := &PluginHandler{}
			got := handler.generateSoapFault(body, &tc.response, nil)
			if got.StatusCode != tc.wantStatus {
				t.Errorf("status = %d, want %d", got.StatusCode, tc.wantStatus)
			}
			if got.Content != tc.wantContent {
				t.Errorf("content = %q, want %q", got.Content, tc.wantContent)
			}
			if got.File != tc.wantFile {
				t.Errorf("file = %q, want %q", got.File, tc.wantFile)
			}
			if got.Delay != delay {
				t.Errorf("delay = %+v, want %+v", got.Delay, delay)
			}
			if got.Fail != tc.response.Fail {
				t.Errorf("fail = %q, want %q", got.Fail, tc.response.Fail)
			}
		})
	}
}

func TestGenerateSoapFaultUsesDeclaredFaultDetail(t *testing.T) {
	parser := newTestParser(t, "testdata/validation-qualified/service.wsdl")
	handler := &PluginHandler{wsdlParser: parser}
	op := parser.GetOperation("getPetById")
	body := &MessageBodyHolder{EnvNamespace: SOAP12RecEnvNamespace}

	got := handler.generateSoapFault(body, &config.Response{StatusCode: http.StatusInternalServerError}, op)
	if !strings.Contains(got.Content, "<env:Detail>") || !strings.Contains(got.Content, "<tns:fault") {
		t.Errorf("expected the declared fault detail, got: %s", got.Content)
	}
	if strings.Contains(got.Content, "getPetByIdResponse") {
		t.Errorf("fault detail must not contain the response wrapper: %s", got.Content)
	}
}

func TestGenerateSoapFaultFallsBackToGenericFault(t *testing.T) {
	parser := newTestParser(t, "testdata/wsdl1-soap11-rpc/service.wsdl")
	handler := &PluginHandler{wsdlParser: parser}
	op := parser.GetOperation("getPetById")
	body := &MessageBodyHolder{EnvNamespace: SOAP12RecEnvNamespace}

	got := handler.generateSoapFault(body, &config.Response{StatusCode: http.StatusInternalServerError}, op)
	if !strings.Contains(got.Content, "<env:Fault>") {
		t.Errorf("expected a generic SOAP fault, got: %s", got.Content)
	}
	if !strings.Contains(got.Content, http.StatusText(http.StatusInternalServerError)) {
		t.Errorf("expected the HTTP status message, got: %s", got.Content)
	}
	if strings.Contains(got.Content, "<env:Detail>") || strings.Contains(got.Content, "<detail>") {
		t.Errorf("operation without a declared fault must not have detail: %s", got.Content)
	}
}

func TestSOAPHandlerValidationFaultUsesDeclaredDetail(t *testing.T) {
	documentRequest := `<pet:getPetByIdRequest xmlns:pet="urn:com:example:petstore"/>`
	rpcRequest := `<pet:getPetById xmlns:pet="urn:com:example:petstore"/>`
	tests := []struct {
		name        string
		wsdlPath    string
		body        string
		contentType string
		detailTag   string
		faultRoot   string
	}{
		{
			name:        "document literal SOAP 1.2",
			wsdlPath:    "testdata/validation-qualified/service.wsdl",
			body:        soap12Envelope(documentRequest),
			contentType: "application/soap+xml",
			detailTag:   "<env:Detail>",
			faultRoot:   "<tns:fault",
		},
		{
			name:        "document literal SOAP 1.1",
			wsdlPath:    "testdata/wsdl1-soap11/service.wsdl",
			body:        soap11Envelope(documentRequest),
			contentType: "text/xml",
			detailTag:   "<detail>",
			faultRoot:   "<tns:fault",
		},
		{
			name:        "RPC literal SOAP 1.2",
			wsdlPath:    "testdata/wsdl1-soap11-rpc-fault/service.wsdl",
			body:        soap12Envelope(rpcRequest),
			contentType: "application/soap+xml",
			detailTag:   "<env:Detail>",
			faultRoot:   "<tns:rpcFault",
		},
		{
			name:        "RPC literal SOAP 1.1",
			wsdlPath:    "testdata/wsdl1-soap11-rpc-fault/service.wsdl",
			body:        soap11Envelope(rpcRequest),
			contentType: "text/xml",
			detailTag:   "<detail>",
			faultRoot:   "<tns:rpcFault",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			handler := newValidationTestHandlerWithWSDL(t, "fail", tc.wsdlPath)
			rs := runSOAPRequestWithContentType(t, handler, tc.body, tc.contentType)
			if !rs.Handled {
				t.Fatal("expected the invalid request to be handled")
			}
			if rs.StatusCode != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d; body: %s", rs.StatusCode, http.StatusBadRequest, rs.Body)
			}
			fault := string(rs.Body)
			mustParseXML(t, fault)
			for _, want := range []string{tc.detailTag, tc.faultRoot, "Request validation failed"} {
				if !strings.Contains(fault, want) {
					t.Errorf("expected %q in fault: %s", want, fault)
				}
			}
			if strings.Contains(fault, "getPetByIdResponse") {
				t.Errorf("fault must not contain the response wrapper: %s", fault)
			}
		})
	}
}

func TestSOAPHandlerValidationFaultWithoutDeclaredFault(t *testing.T) {
	handler := newValidationTestHandlerWithWSDL(t, "fail", "testdata/wsdl1-soap11-rpc/service.wsdl")
	body := soap12Envelope(`<pet:getPetById xmlns:pet="urn:com:example:petstore"/>`)
	rs := runSOAPRequest(t, handler, body)
	if rs.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d; body: %s", rs.StatusCode, http.StatusBadRequest, rs.Body)
	}
	fault := string(rs.Body)
	if !strings.Contains(fault, "Request validation failed") {
		t.Errorf("expected a validation fault, got: %s", fault)
	}
	if strings.Contains(fault, "<env:Detail>") || strings.Contains(fault, "<detail>") {
		t.Errorf("operation without a declared fault must not have detail: %s", fault)
	}
}

func TestSOAPFaultGenerationFailureFallsBackToGenericFault(t *testing.T) {
	parser := newTestParser(t, "testdata/validation-qualified/service.wsdl")
	handler := &PluginHandler{wsdlParser: parser}
	op := parser.GetOperation("getPetById")
	if op == nil {
		t.Fatal("getPetById operation not found")
	}

	var missingMessage wsdlmsg.Message = &wsdlmsg.ElementMessage{
		Element: &xml.Name{Space: testPetstoreNS, Local: "missingFault"},
	}
	opWithMissingFault := *op
	opWithMissingFault.Fault = &missingMessage

	assertGenericFault := func(t *testing.T, fault, wantMessage string) {
		t.Helper()
		doc := mustParseXML(t, fault)
		messageNode := xmlquery.FindOne(doc, "//*[local-name()='Text']")
		if messageNode == nil {
			t.Fatalf("no SOAP 1.2 fault message found in: %s", fault)
		}
		if got := messageNode.InnerText(); got != wantMessage {
			t.Errorf("fault message = %q, want %q", got, wantMessage)
		}
		if strings.Contains(fault, "<env:Detail>") || strings.Contains(fault, "<detail>") {
			t.Errorf("fault generation failure must not include partial detail: %s", fault)
		}
	}

	t.Run("validation failure", func(t *testing.T) {
		rs := response.NewResponseState()
		handler.failWithSOAPFaultForOperation(SOAP12, SOAP12RecEnvNamespace, rs, &opWithMissingFault,
			"bad <request>", http.StatusBadRequest)
		if rs.StatusCode != http.StatusBadRequest {
			t.Errorf("status = %d, want %d", rs.StatusCode, http.StatusBadRequest)
		}
		assertGenericFault(t, string(rs.Body), "bad <request>")
	})

	t.Run("generated response", func(t *testing.T) {
		body := &MessageBodyHolder{EnvNamespace: SOAP12RecEnvNamespace}
		got := handler.generateSoapFault(body, &config.Response{StatusCode: http.StatusInternalServerError}, &opWithMissingFault)
		assertGenericFault(t, got.Content, http.StatusText(http.StatusInternalServerError))
	})
}
