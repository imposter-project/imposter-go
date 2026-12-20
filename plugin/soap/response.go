package soap

import (
	"fmt"
	"github.com/imposter-project/imposter-go/internal/config"
	"github.com/imposter-project/imposter-go/internal/exchange"
	"github.com/imposter-project/imposter-go/internal/response"
	"github.com/imposter-project/imposter-go/pkg/logger"
	"net/http"
)

// failWithSOAPFault fails the request and sends a generic SOAP fault response.
func (h *PluginHandler) failWithSOAPFault(soapVersion SOAPVersion, envNamespace string, rs *exchange.ResponseState, message string, statusCode int) {
	h.writeSOAPFault(soapVersion, rs, buildSOAPFault(soapVersion, envNamespace, message, ""), statusCode)
}

// failWithSOAPFaultForOperation fails the request with a SOAP fault. When the
// operation declares a fault message, its schema is used to populate the fault
// detail; otherwise the response is a generic SOAP fault.
func (h *PluginHandler) failWithSOAPFaultForOperation(soapVersion SOAPVersion, envNamespace string, rs *exchange.ResponseState, op *Operation, message string, statusCode int) {
	fault := h.buildSOAPFaultForOperation(soapVersion, envNamespace, op, message)
	h.writeSOAPFault(soapVersion, rs, fault, statusCode)
}

// buildSOAPFaultForOperation builds a SOAP fault with the operation's declared
// fault detail when one is available. Generation failures fall back to a
// generic fault rather than preventing the mock from responding.
func (h *PluginHandler) buildSOAPFaultForOperation(soapVersion SOAPVersion, envNamespace string, op *Operation, message string) string {
	detail, err := h.generateFaultDetail(op)
	if err != nil {
		logger.Warnf("failed to generate example XML for fault: %v", err)
		detail = ""
	}
	return buildSOAPFault(soapVersion, envNamespace, message, detail)
}

// writeSOAPFault writes a complete SOAP fault response to the exchange.
func (h *PluginHandler) writeSOAPFault(soapVersion SOAPVersion, rs *exchange.ResponseState, fault string, statusCode int) {
	rs.Headers["Content-Type"] = getResponseContentType(soapVersion)
	rs.StatusCode = statusCode
	rs.Body = []byte(fault)
}

// buildSOAPFault builds a complete SOAP fault envelope. The message is plain
// text and is escaped here; detail is XML generated from the WSDL fault schema.
func buildSOAPFault(soapVersion SOAPVersion, envNamespace, message, detail string) string {
	detailXML := ""
	if detail != "" {
		if soapVersion == SOAP12 {
			detailXML = "\n            <env:Detail>" + detail + "</env:Detail>"
		} else {
			detailXML = "\n            <detail>" + detail + "</detail>"
		}
	}

	var faultXML string
	if soapVersion == SOAP12 {
		faultXML = fmt.Sprintf(`<env:Fault>
            <env:Code>
                <env:Value>env:Receiver</env:Value>
            </env:Code>
            <env:Reason>
                <env:Text>%s</env:Text>
            </env:Reason>%s
        </env:Fault>`, escapeXMLText(message), detailXML)
	} else {
		faultXML = fmt.Sprintf(`<env:Fault>
            <faultcode>env:Server</faultcode>
            <faultstring>%s</faultstring>%s
        </env:Fault>`, escapeXMLText(message), detailXML)
	}

	return wrapInEnvelope(faultXML, envNamespace)
}

// generateFaultDetail generates the detail element for an operation's declared
// fault message. Fault details are document-style content, so no RPC operation
// wrapper is added even when the operation itself uses RPC style.
func (h *PluginHandler) generateFaultDetail(op *Operation) (string, error) {
	if op == nil || op.Fault == nil || *op.Fault == nil {
		return "", nil
	}
	return generateExampleXMLForRole(op, op.Fault, h.wsdlParser.GetSchemaSystem(), h.wsdlParser.GetTargetNamespace(), exampleMessageFault)
}

// processResponse processes and sends the SOAP response
func (h *PluginHandler) processResponse(
	exch *exchange.Exchange,
	body *MessageBodyHolder,
	reqMatcher *config.RequestMatcher,
	resp *config.Response,
	op *Operation,
	respProc response.Processor,
) {
	// Set content type for SOAP response
	exch.ResponseState.Headers["Content-Type"] = getResponseContentType(body.GetSOAPVersion())

	var finalResp *config.Response
	if resp.StatusCode == http.StatusInternalServerError || resp.SoapFault {
		soapResp := h.generateSoapFault(body, resp, op)
		finalResp = &soapResp
	} else {
		finalResp = resp
	}

	// Replace example placeholder in the response content
	if finalResp.Content == soapExamplePlaceholder {
		// note: this updates the config by reference, meaning the placeholder is replaced in the original config
		finalResp.Content = h.replaceExamplePlaceholder(op, body)
	}

	// Standard response processor
	respProc(exch, reqMatcher, finalResp)
}

// generateSoapFault applies a SOAP fault response if the response status code is 500 or if the response is marked as a SOAP fault.
func (h *PluginHandler) generateSoapFault(body *MessageBodyHolder, resp *config.Response, op *Operation) config.Response {
	var statusCode int
	if resp.StatusCode != 0 {
		statusCode = resp.StatusCode
	} else {
		statusCode = http.StatusInternalServerError
	}
	faultResp := config.Response{
		StatusCode: statusCode,
		Delay:      resp.Delay,
		Fail:       resp.Fail,
	}
	if resp.Content != "" {
		faultResp.Content = resp.Content
	} else if resp.File != "" {
		faultResp.File = resp.File
	} else {
		message := http.StatusText(statusCode)
		if message == "" {
			message = "SOAP fault"
		}
		faultResp.Content = h.buildSOAPFaultForOperation(body.GetSOAPVersion(), body.EnvNamespace, op, message)
	}
	return faultResp
}

// replaceExamplePlaceholder replaces example placeholders in a template with a generated example response.
func (h *PluginHandler) replaceExamplePlaceholder(op *Operation, body *MessageBodyHolder) string {
	exampleXml, err := generateExampleXML(op, op.Output, h.wsdlParser.GetSchemaSystem(), h.wsdlParser.GetTargetNamespace(), true)
	if err != nil {
		logger.Warnf("failed to generate example XML for operation %s: %v", op.Name, err)
		return ""
	}
	exampleResponse := wrapInEnvelope(exampleXml, body.EnvNamespace)
	return exampleResponse
}
