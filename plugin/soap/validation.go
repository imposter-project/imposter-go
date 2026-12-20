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
// WSDL parser extracted, plus a synthetic request wrapper schema for each
// RPC-style operation. It returns nil when request validation is not enabled,
// or when the schema cannot be compiled — in the latter case a warning is
// logged and validation is left disabled, so an optional feature can never stop
// the mock from serving requests.
func newRequestValidator(cfg *config.Config, parser wsdlparser.WSDLParser) *requestValidator {
	if cfg.Validation == nil || !cfg.Validation.IsRequestValidationEnabled() {
		return nil
	}

	schemaSystem := parser.GetSchemaSystem()

	// Collect the WSDL's own schemas, excluding the base XSD datatypes (which
	// the validator provides built-in), keyed by file name so they can be
	// re-staged alongside the synthetic wrapper schemas. The parser may
	// register several logical schemas against the same extracted file (it
	// deduplicates schemas by content), so an already-collected name is
	// skipped: re-staging it would duplicate its element declarations.
	schemas := make(map[string][]byte)
	for _, s := range (*schemaSystem).GetSchemas() {
		if s.TargetNamespace == xmlSchemaNamespace {
			continue
		}
		name := filepath.Base(s.FilePath)
		if _, exists := schemas[name]; exists {
			continue
		}
		content, err := os.ReadFile(s.FilePath)
		if err != nil {
			logger.Warnf("SOAP request validation is enabled but the schema %s could not be read: %v; validation disabled", s.FilePath, err)
			return nil
		}
		schemas[name] = content
	}
	if len(schemas) == 0 {
		logger.Warnf("SOAP request validation is enabled but the WSDL defines no XSD schemas; validation disabled")
		return nil
	}

	wrappers := buildRPCWrapperSchemas(parser, schemas)

	schema, err := compileValidationSchema(schemas, wrappers)
	if err != nil {
		logger.Warnf("SOAP request validation is enabled but the WSDL schemas failed to compile: %v; validation disabled", err)
		return nil
	}

	logger.Debugf("SOAP request validation enabled (%d schema file(s) compiled, %d RPC wrapper(s) synthesised)",
		len(schemas), len(wrappers))
	return &requestValidator{schema: schema}
}

// compileValidationSchema assembles the WSDL's schemas — plus any synthetic
// request wrapper schemas — into a single validation schema. Element
// declarations are resolved by QName at validation time, so one assembled
// schema covers every operation's request element.
//
// The schemas are first staged into a temporary directory and loaded as they
// are. If that fails, they are cleaned and the load retried: the WSDL parser's
// extraction can introduce artefacts that strict XSD rejects — notably a name
// attribute inherited from the WSDL's <definitions> element, and imports of a
// schema's own target namespace — none of which change the schemas' meaning.
// Cleaning is therefore a safe fallback.
func compileValidationSchema(schemas, wrappers map[string][]byte) (*xsd.Schema, error) {
	schema, err := loadStagedSchemas(schemas, wrappers, false)
	if err == nil {
		return schema, nil
	}
	logger.Debugf("SOAP request validation: schemas did not load as extracted (%v); retrying with cleaned copies", err)
	return loadStagedSchemas(schemas, wrappers, true)
}

// loadStagedSchemas copies the schemas, and any synthetic wrapper schemas,
// into a fresh temporary directory — preserving the file names so that any
// relative imports between them continue to resolve — and compiles the copies.
// When clean is set each document is passed through cleanSchemaDocument first.
// The validator reads every document eagerly while assembling, so the
// temporary directory is removed once loading has completed.
func loadStagedSchemas(schemas, wrappers map[string][]byte, clean bool) (*xsd.Schema, error) {
	dir, err := os.MkdirTemp("", "imposter-soap-xsd-*")
	if err != nil {
		return nil, fmt.Errorf("failed to create temporary schema directory: %w", err)
	}

	staged, err := stageSchemas(dir, schemas, wrappers, clean)
	if err != nil {
		os.RemoveAll(dir)
		return nil, err
	}
	defer os.RemoveAll(dir)

	return xsd.LoadFiles(staged, xsd.Options{})
}

// stageSchemas writes each schema and wrapper into dir, optionally cleaning it
// first, and returns the staged paths.
func stageSchemas(dir string, schemas, wrappers map[string][]byte, clean bool) ([]string, error) {
	staged := make([]string, 0, len(schemas)+len(wrappers))
	write := func(name string, content []byte) error {
		if clean {
			cleaned, err := cleanSchemaDocument(content)
			if err != nil {
				return fmt.Errorf("failed to clean schema %s: %w", name, err)
			}
			content = cleaned
		}
		out := filepath.Join(dir, name)
		if err := os.WriteFile(out, content, 0644); err != nil {
			return fmt.Errorf("failed to write schema %s: %w", out, err)
		}
		staged = append(staged, out)
		return nil
	}

	for name, content := range schemas {
		if err := write(name, content); err != nil {
			return nil, err
		}
	}
	for name, content := range wrappers {
		if err := write(name, content); err != nil {
			return nil, err
		}
	}
	return staged, nil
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
// the SOAP Body against the WSDL schema. It returns a list of human-readable
// validation error messages; an empty slice means the request is valid, or could
// not be assessed (in which case validation fails open). The shared SOAP fault
// builder escapes these messages when constructing the response XML.
//
// Only element children that the schema declares as global elements are
// validated. This covers document/literal operations, whose request element is
// declared in the WSDL, and RPC/literal operations, whose request wrapper is
// declared by a schema synthesised at startup (see buildRPCWrapperSchemas).
// Any request shape with no declared element to validate against — for
// example a body that matches no operation the WSDL knows — is skipped rather
// than rejected, since the absence of a declaration reflects a limit of this
// validation strategy, not a defect in the request.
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
// human-readable messages. Each entry combines the failure description with its
// location in the request. XML escaping is handled by the shared SOAP fault
// builder.
func formatValidationErrors(errs []*xsd.ValidationError) []string {
	messages := make([]string, 0, len(errs))
	for _, e := range errs {
		msg := e.Message
		if e.Path != "" {
			msg = fmt.Sprintf("%s (at %s)", msg, e.Path)
		}
		messages = append(messages, msg)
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
