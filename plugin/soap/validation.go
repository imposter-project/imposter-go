package soap

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/antchfx/xmlquery"
	"github.com/imposter-project/imposter-go/internal/config"
	"github.com/imposter-project/imposter-go/pkg/logger"
	"github.com/knroy/go-xml/v2/xdm"
	"github.com/knroy/go-xml/v2/xsd"
	wsdlparser "github.com/outofcoffee/go-wsdl-parser"
)

// xmlSchemaNamespace is the target namespace of the XSD schema-for-schemas (the
// base datatypes). The XML Schema validator provides these types built-in, so
// the base schema is excluded when assembling the validation schema: loading it
// alongside the WSDL's own schemas fails with "redefines the built-in type"
// errors.
const xmlSchemaNamespace = "http://www.w3.org/2001/XMLSchema"

// maxValidationErrors bounds how many XSD validation failures are collected and
// reported, so a badly-formed request cannot produce an unbounded fault message.
const maxValidationErrors = 10

// requestValidator validates SOAP request bodies against the XSD schemas
// referenced by the WSDL. A validator is created only when request validation
// is enabled in the configuration; otherwise it is nil and no validation is
// performed.
//
// The compiled schema is immutable and safe for concurrent use, so it is built
// once at startup and shared across requests.
type requestValidator struct {
	schema *xsd.Schema
}

// responseValidationUnsupported reports whether response validation has been
// explicitly configured. The SOAP plugin validates requests only, so any such
// setting is silently ignored; the caller uses this to warn the user. It is a
// pure predicate so the decision is unit-testable independently of logging.
func responseValidationUnsupported(cfg *config.Config) bool {
	return cfg.Validation != nil &&
		cfg.Validation.Response != nil &&
		cfg.Validation.IsResponseValidationEnabled()
}

// warnIfResponseValidationConfigured logs a warning when response validation is
// configured for a SOAP mock, where it is not supported.
func warnIfResponseValidationConfigured(cfg *config.Config) {
	if responseValidationUnsupported(cfg) {
		logger.Warnf("SOAP plugin validates requests only; validation.response is set but will be ignored")
	}
}

// newRequestValidator compiles the validation schema from the XSD schemas the
// WSDL parser extracted. It returns nil when request validation is not enabled,
// or when the schema cannot be compiled — in the latter case a warning is
// logged and validation is left disabled, so an optional feature can never stop
// the mock from serving requests.
func newRequestValidator(cfg *config.Config, parser wsdlparser.WSDLParser) *requestValidator {
	if cfg.Validation == nil || !cfg.Validation.IsRequestValidationEnabled() {
		return nil
	}

	schemaSystem := parser.GetSchemaSystem()
	schemas := (*schemaSystem).GetSchemas()

	// Collect the WSDL's own schemas, excluding the base XSD datatypes (which
	// the validator provides built-in).
	var paths []string
	for _, s := range schemas {
		if s.TargetNamespace == xmlSchemaNamespace {
			continue
		}
		paths = append(paths, s.FilePath)
	}
	if len(paths) == 0 {
		logger.Warnf("SOAP request validation is enabled but the WSDL defines no XSD schemas; validation disabled")
		return nil
	}

	schema, err := compileValidationSchema(paths)
	if err != nil {
		logger.Warnf("SOAP request validation is enabled but the WSDL schemas failed to compile: %v; validation disabled", err)
		return nil
	}

	logger.Debugf("SOAP request validation enabled (%d schema file(s) compiled)", len(paths))
	return &requestValidator{schema: schema}
}

// compileValidationSchema assembles the WSDL's schemas into a single validation
// schema. Element declarations are resolved by QName at validation time, so one
// assembled schema covers every operation's request element.
//
// The extracted schemas are first loaded as they are. If that fails, they are
// cleaned and retried: the WSDL parser's extraction can introduce artefacts that
// strict XSD rejects — notably a name attribute inherited from the WSDL's
// <definitions> element, and imports of a schema's own target namespace — none of
// which change the schemas' meaning. Cleaning is therefore a safe fallback.
func compileValidationSchema(paths []string) (*xsd.Schema, error) {
	if schema, err := xsd.LoadFiles(paths, xsd.Options{}); err == nil {
		return schema, nil
	} else {
		logger.Debugf("SOAP request validation: schemas did not load as extracted (%v); retrying with cleaned copies", err)
	}

	cleaned, err := writeCleanedSchemas(paths)
	if err != nil {
		return nil, err
	}
	// The validator reads every document eagerly while assembling, so the
	// temporary copies are not needed once loading succeeds.
	defer os.RemoveAll(filepath.Dir(cleaned[0]))

	schema, err := xsd.LoadFiles(cleaned, xsd.Options{})
	if err != nil {
		return nil, err
	}
	return schema, nil
}

// writeCleanedSchemas writes a cleaned copy of each schema into a fresh
// temporary directory, preserving the original file names so that any relative
// imports between them continue to resolve. It returns the paths of the cleaned
// copies.
func writeCleanedSchemas(paths []string) ([]string, error) {
	dir, err := os.MkdirTemp("", "imposter-soap-xsd-*")
	if err != nil {
		return nil, fmt.Errorf("failed to create temporary schema directory: %w", err)
	}

	cleaned := make([]string, 0, len(paths))
	for _, p := range paths {
		content, err := os.ReadFile(p)
		if err != nil {
			os.RemoveAll(dir)
			return nil, fmt.Errorf("failed to read schema %s: %w", p, err)
		}
		cleanedContent, err := cleanSchemaDocument(content)
		if err != nil {
			os.RemoveAll(dir)
			return nil, fmt.Errorf("failed to clean schema %s: %w", p, err)
		}
		out := filepath.Join(dir, filepath.Base(p))
		if err := os.WriteFile(out, cleanedContent, 0644); err != nil {
			os.RemoveAll(dir)
			return nil, fmt.Errorf("failed to write cleaned schema %s: %w", out, err)
		}
		cleaned = append(cleaned, out)
	}
	return cleaned, nil
}

// cleanSchemaDocument removes artefacts that the WSDL parser's schema extraction
// can introduce and that strict XSD processing rejects, without changing the
// schema's meaning:
//
//   - a name attribute on the root xs:schema element, inherited from the WSDL's
//     enclosing element (xs:schema has no name attribute in the XSD namespace);
//   - import/include/redefine declarations that reference the schema's own
//     target namespace, which XSD forbids (schemas sharing a namespace are
//     loaded together, so the reference is redundant).
func cleanSchemaDocument(content []byte) ([]byte, error) {
	doc, err := xmlquery.Parse(bytes.NewReader(content))
	if err != nil {
		return nil, err
	}

	root := firstElementChild(doc)
	if root == nil {
		return nil, fmt.Errorf("no root element")
	}

	var attrs []xmlquery.Attr
	for _, a := range root.Attr {
		if a.Name.Space == "" && a.Name.Local == "name" {
			continue
		}
		attrs = append(attrs, a)
	}
	root.Attr = attrs

	targetNamespace := attributeValue(root.Attr, "targetNamespace")
	for _, child := range root.ChildNodes() {
		switch localName(child.Data) {
		case "import", "include", "redefine":
			if attributeValue(child.Attr, "namespace") == targetNamespace {
				xmlquery.RemoveFromTree(child)
			}
		}
	}

	return []byte(root.OutputXML(true)), nil
}

// firstElementChild returns the first element node among a node's children, or
// nil if there is none.
func firstElementChild(n *xmlquery.Node) *xmlquery.Node {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == xmlquery.ElementNode {
			return c
		}
	}
	return nil
}

// localName strips any namespace prefix from a qualified name.
func localName(qualified string) string {
	if i := strings.IndexByte(qualified, ':'); i >= 0 {
		return qualified[i+1:]
	}
	return qualified
}

// attributeValue returns the value of the first attribute with the given local
// name, or an empty string if there is none.
func attributeValue(attrs []xmlquery.Attr, local string) string {
	for _, a := range attrs {
		if a.Name.Local == local {
			return a.Value
		}
	}
	return ""
}

// validate parses the SOAP request body and validates the first element child of
// the SOAP Body against the WSDL schema. It returns a list of XML-escaped,
// human-readable validation error messages; an empty slice means the request is
// valid, or could not be assessed (in which case validation fails open).
//
// Only element children that the schema declares as global elements are
// validated. This covers document/literal operations, whose request element is
// declared in the WSDL, and naturally skips request shapes that have no declared
// element to validate against — notably RPC/literal, whose body carries an
// operation-named wrapper that is not itself a schema element, and composite
// messages. Skipping those avoids false rejections; validating them would require
// synthesising wrapper schemas.
func (v *requestValidator) validate(body []byte) []string {
	tree, err := xdm.ParseString(string(body), xdm.ParseOptions{})
	if err != nil {
		// Envelope structure is validated separately by parseBody; a parse
		// failure here is not a schema-validation concern, so fail open.
		logger.Debugf("SOAP request validation: could not parse body for validation: %v", err)
		return nil
	}

	bodyChild := findBodyChild(tree.Root)
	if bodyChild == nil {
		// Nothing to validate (e.g. an empty body). Envelope structure is
		// handled elsewhere.
		return nil
	}

	if !v.schema.HasElementDeclaration(bodyChild.Name()) {
		logger.Debugf("SOAP request validation: no schema declaration for <%s %s>, skipping",
			bodyChild.Name().URI, bodyChild.Name().Local)
		return nil
	}

	if err := v.schema.Validate(bodyChild, xsd.ValidateOptions{MaxErrors: maxValidationErrors}); err != nil {
		var invalid *xsd.ValidationErrors
		if errors.As(err, &invalid) {
			return formatValidationErrors(invalid.Errors)
		}
		// A non-validation error (e.g. a resource limit was hit): don't fail the
		// request on the strength of an incomplete assessment.
		logger.Debugf("SOAP request validation: unexpected error, failing open: %v", err)
		return nil
	}
	return nil
}

// formatValidationErrors renders XSD validation failures as concise,
// XML-escaped messages. Each entry combines the failure description with its
// location in the request.
func formatValidationErrors(errs []*xsd.ValidationError) []string {
	messages := make([]string, 0, len(errs))
	for _, e := range errs {
		msg := e.Message
		if e.Path != "" {
			msg = fmt.Sprintf("%s (at %s)", msg, e.Path)
		}
		messages = append(messages, escapeXMLText(msg))
	}
	return messages
}

// escapeXMLText escapes s so it is safe to embed as XML character data, which
// matters because validation messages quote element names and values supplied by
// the request.
func escapeXMLText(s string) string {
	var buf strings.Builder
	if err := xml.EscapeText(&buf, []byte(s)); err != nil {
		// EscapeText only fails if the writer fails; strings.Builder never does.
		return s
	}
	return buf.String()
}

// formatValidationFaultMessage builds the SOAP fault string reported when a
// request fails validation.
func formatValidationFaultMessage(messages []string) string {
	if len(messages) == 0 {
		return "Request validation failed"
	}
	return "Request validation failed: " + strings.Join(messages, "; ")
}

// findBodyChild locates the first element child of the SOAP Body element. The
// input is the document node of a parsed request; the envelope and body are
// found by local name, which is safe here because parseBody has already rejected
// non-SOAP envelopes before validation runs.
func findBodyChild(root *xdm.Node) *xdm.Node {
	var envelope *xdm.Node
	for _, c := range root.ChildElements() {
		if c.Kind() == xdm.KindElement && c.Name().Local == "Envelope" {
			envelope = c
			break
		}
	}
	if envelope == nil {
		return nil
	}

	var body *xdm.Node
	for _, c := range envelope.ChildElements() {
		if c.Kind() == xdm.KindElement && c.Name().Local == "Body" {
			body = c
			break
		}
	}
	if body == nil {
		return nil
	}

	for _, c := range body.ChildElements() {
		if c.Kind() == xdm.KindElement {
			return c
		}
	}
	return nil
}
