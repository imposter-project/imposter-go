package soap

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/antchfx/xmlquery"
	"github.com/imposter-project/imposter-go/pkg/logger"
	wsdlparser "github.com/outofcoffee/go-wsdl-parser"
)

// Namespaces of the SOAP 1.1 and 1.2 binding elements, used to recognise
// binding declarations in the WSDL document.
const (
	soap11BindingNamespace = "http://schemas.xmlsoap.org/wsdl/soap/"
	soap12BindingNamespace = "http://schemas.xmlsoap.org/wsdl/soap12/"
)

// rpcPartKind distinguishes the two kinds of WSDL message part.
type rpcPartKind int

const (
	// rpcPartElement is a part that references a globally declared element.
	rpcPartElement rpcPartKind = iota
	// rpcPartType is a part that references a named type.
	rpcPartType
)

// rpcPart is one part of an RPC operation's input message, with its
// reference resolved to a namespace and local name.
type rpcPart struct {
	kind      rpcPartKind
	name      string // the part name
	namespace string // the element's (element part) or type's (type part) namespace
	local     string // the element's (element part) or type's (type part) local name
}

// rpcWrapperSchemaFilename returns the file name of the synthetic wrapper
// schema for the named operation. The imposter- prefix cannot collide with the
// parser's extracted schema file names (schema_N.xsd and imported basenames).
func rpcWrapperSchemaFilename(opName string) string {
	return fmt.Sprintf("imposter-rpc-wrapper-%s.xsd", opName)
}

// buildRPCWrapperSchemas returns one synthetic XSD schema per RPC-style
// operation, declaring the request wrapper element that a literal RPC request
// carries in its SOAP body. Per WSDL 1.1 the body's root element is named
// after the operation, in the WSDL's target namespace, and holds one child
// element per part of the input message. The parser does not declare these
// wrappers, so without them the declared-element gate could not assess RPC
// requests.
//
// Operations whose wrapper cannot be constructed are skipped — an encoded
// body, a global element already declared with the operation's name, an
// unresolvable part reference, or a message whose parts cannot be determined.
// The gate then treats such requests as unassessable, so they are skipped
// rather than risked a false rejection.
func buildRPCWrapperSchemas(parser wsdlparser.WSDLParser, schemas map[string][]byte) map[string][]byte {
	targetNamespace := parser.GetTargetNamespace()
	doc := parser.GetWSDLDoc()
	if targetNamespace == "" || doc == nil {
		return nil
	}

	namespaces := collectXMLNamespaces(doc)
	declared := declaredElementNames(schemas)

	wrappers := make(map[string][]byte)
	for opName, op := range parser.GetOperations() {
		if !strings.EqualFold(op.Style, wsdlparser.StyleRPC) {
			continue
		}
		if op.Input == nil {
			continue
		}
		if bindingHasEncodedBody(doc, opName) {
			logger.Debugf("SOAP request validation: RPC operation %s uses encoded bodies, so its requests are not validated", opName)
			continue
		}
		if declared[targetNamespace][opName] {
			logger.Debugf("SOAP request validation: element %s is already declared in the WSDL, so no RPC wrapper is synthesised", opName)
			continue
		}
		parts, err := rpcInputParts(doc, namespaces, opName)
		if err != nil {
			logger.Debugf("SOAP request validation: unable to determine the input parts of RPC operation %s: %v; its requests are not validated", opName, err)
			continue
		}
		wrappers[rpcWrapperSchemaFilename(opName)] = renderRPCWrapperSchema(opName, parts, targetNamespace)
	}
	return wrappers
}

// rpcInputParts resolves the parts of the named operation's input message from
// the WSDL document. The operation's own messages are normalised to
// element-based form by the parser, so the parts are read from the WSDL's
// portType and message declarations, which are still available on the document
// node.
func rpcInputParts(doc *xmlquery.Node, namespaces map[string]string, opName string) ([]rpcPart, error) {
	messageLocal, err := inputMessageLocalPart(doc, opName)
	if err != nil {
		return nil, err
	}

	messageNode := xmlquery.FindOne(doc, fmt.Sprintf("//*[local-name()='message' and @name='%s']", messageLocal))
	if messageNode == nil {
		return nil, fmt.Errorf("input message %s is not defined", messageLocal)
	}

	var parts []rpcPart
	for c := messageNode.FirstChild; c != nil; c = c.NextSibling {
		if c.Type != xmlquery.ElementNode || elementLocalName(c) != "part" {
			continue
		}
		part, err := resolveRPCPart(c, namespaces)
		if err != nil {
			return nil, err
		}
		parts = append(parts, part)
	}
	if len(parts) == 0 {
		return nil, fmt.Errorf("input message %s has no parts", messageLocal)
	}
	return parts, nil
}

// inputMessageLocalPart returns the local name of the input message referenced
// by the named operation's portType declaration(s). A single distinct message
// must be found.
func inputMessageLocalPart(doc *xmlquery.Node, opName string) (string, error) {
	distinct := make(map[string]bool)
	for _, opNode := range xmlquery.Find(doc, fmt.Sprintf("//*[local-name()='operation' and @name='%s']", opName)) {
		for c := opNode.FirstChild; c != nil; c = c.NextSibling {
			if c.Type != xmlquery.ElementNode || elementLocalName(c) != "input" {
				continue
			}
			if message := c.SelectAttr("message"); message != "" {
				distinct[wsdlparser.GetLocalPart(message)] = true
			}
		}
	}
	if len(distinct) != 1 {
		return "", fmt.Errorf("%d distinct input messages are referenced", len(distinct))
	}
	for name := range distinct {
		return name, nil
	}
	return "", fmt.Errorf("no input message is referenced")
}

// resolveRPCPart reads one WSDL part element into an rpcPart, resolving the
// element or type QName to a namespace and local name.
func resolveRPCPart(node *xmlquery.Node, namespaces map[string]string) (rpcPart, error) {
	name := node.SelectAttr("name")
	if name == "" {
		return rpcPart{}, fmt.Errorf("a part has no name")
	}
	if qname := node.SelectAttr("element"); qname != "" {
		namespace, local, ok := resolveQName(qname, namespaces)
		if !ok {
			return rpcPart{}, fmt.Errorf("the element reference %s of part %s cannot be resolved", qname, name)
		}
		return rpcPart{kind: rpcPartElement, name: name, namespace: namespace, local: local}, nil
	}
	if qname := node.SelectAttr("type"); qname != "" {
		namespace, local, ok := resolveQName(qname, namespaces)
		if !ok {
			return rpcPart{}, fmt.Errorf("the type reference %s of part %s cannot be resolved", qname, name)
		}
		return rpcPart{kind: rpcPartType, name: name, namespace: namespace, local: local}, nil
	}
	return rpcPart{}, fmt.Errorf("part %s declares neither an element nor a type", name)
}

// renderRPCWrapperSchema renders the synthetic schema declaring the request
// wrapper of an RPC operation: a global element named after the operation,
// containing one element per input message part, in order. Element parts are
// referenced by QName; type parts are declared inline within the wrapper,
// which keeps them from colliding with the part elements the parser itself
// synthesises.
func renderRPCWrapperSchema(opName string, parts []rpcPart, targetNamespace string) []byte {
	// Allocate a prefix for every namespace the parts reference, so that all
	// declarations sit on the schema root before first use.
	var extraPrefixes []struct{ prefix, namespace string }
	prefixFor := func(namespace string) string {
		switch namespace {
		case xmlSchemaNamespace:
			return "xs"
		case targetNamespace:
			return "tns"
		}
		for _, extra := range extraPrefixes {
			if extra.namespace == namespace {
				return extra.prefix
			}
		}
		prefix := fmt.Sprintf("ns%d", len(extraPrefixes)+1)
		extraPrefixes = append(extraPrefixes, struct{ prefix, namespace string }{prefix, namespace})
		return prefix
	}
	for _, part := range parts {
		prefixFor(part.namespace)
	}

	var b strings.Builder
	b.WriteString("<xs:schema xmlns:xs=\"")
	b.WriteString(xmlEscapeAttr(xmlSchemaNamespace))
	b.WriteString("\" xmlns:tns=\"")
	b.WriteString(xmlEscapeAttr(targetNamespace))
	b.WriteString("\" targetNamespace=\"")
	b.WriteString(xmlEscapeAttr(targetNamespace))
	b.WriteString("\" elementFormDefault=\"qualified\">")
	for _, extra := range extraPrefixes {
		b.WriteString(" xmlns:")
		b.WriteString(extra.prefix)
		b.WriteString("=\"")
		b.WriteString(xmlEscapeAttr(extra.namespace))
		b.WriteString("\"")
	}
	b.WriteString("<xs:element name=\"")
	b.WriteString(opName)
	b.WriteString("\"><xs:complexType><xs:sequence>")
	for _, part := range parts {
		if part.kind == rpcPartElement {
			fmt.Fprintf(&b, "<xs:element ref=\"%s:%s\"/>", prefixFor(part.namespace), part.local)
		} else {
			fmt.Fprintf(&b, "<xs:element name=\"%s\" type=\"%s:%s\"/>", part.name, prefixFor(part.namespace), part.local)
		}
	}
	b.WriteString("</xs:sequence></xs:complexType></xs:element></xs:schema>")
	return []byte(b.String())
}

// bindingHasEncodedBody reports whether any SOAP binding for the named
// operation declares an encoded body: a soap:body or soap:header element with
// use="encoded", or an explicit encodingStyle. (In WSDL 1.1 the use attribute
// sits on soap:body, where it defaults to literal.) SOAP encoding lives
// outside XSD, so such requests are not assessable against the schema and
// callers skip them rather than risk a false rejection.
func bindingHasEncodedBody(doc *xmlquery.Node, opName string) bool {
	for _, opNode := range xmlquery.Find(doc, fmt.Sprintf("//*[local-name()='operation' and @name='%s']", opName)) {
		if parent := opNode.Parent; parent == nil || elementLocalName(parent) != "binding" {
			continue // a portType operation, not a binding operation
		}
		for _, bodyNode := range xmlquery.Find(opNode, ".//*[local-name()='body' or local-name()='header']") {
			if !isSOAPBindingNamespace(bodyNode.NamespaceURI) {
				continue
			}
			if bodyNode.SelectAttr("use") == "encoded" || bodyNode.SelectAttr("encodingStyle") != "" {
				return true
			}
		}
	}
	return false
}

// isSOAPBindingNamespace reports whether the given namespace is that of a
// SOAP 1.1 or 1.2 binding element.
func isSOAPBindingNamespace(namespace string) bool {
	return namespace == soap11BindingNamespace || namespace == soap12BindingNamespace
}

// elementLocalName returns the local name of an element node.
func elementLocalName(n *xmlquery.Node) string {
	return n.Data
}

// collectXMLNamespaces maps each prefix declared anywhere in the document —
// the default namespace under the empty key — to its namespace URI, so that
// QNames used in the WSDL can be resolved. A prefix bound inconsistently
// across the document is dropped.
func collectXMLNamespaces(doc *xmlquery.Node) map[string]string {
	namespaces := make(map[string]string)
	inconsistent := make(map[string]bool)

	var walk func(n *xmlquery.Node)
	walk = func(n *xmlquery.Node) {
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if c.Type != xmlquery.ElementNode {
				continue
			}
			for _, a := range c.Attr {
				if a.Name.Space != "xmlns" {
					continue
				}
				if previous, exists := namespaces[a.Name.Local]; exists && previous != a.Value {
					inconsistent[a.Name.Local] = true
					continue
				}
				namespaces[a.Name.Local] = a.Value
			}
			walk(c)
		}
	}
	walk(doc)

	for prefix := range inconsistent {
		delete(namespaces, prefix)
	}
	return namespaces
}

// resolveQName resolves a QName as it appears in the WSDL to a namespace URI
// and local name. ok is false when the prefix (or the default namespace, for
// an unqualified name) is not declared, or the name is empty.
func resolveQName(qname string, namespaces map[string]string) (namespace, local string, ok bool) {
	prefix := ""
	if i := strings.IndexByte(qname, ':'); i >= 0 {
		prefix, local = qname[:i], qname[i+1:]
	} else {
		local = qname
	}
	namespace, found := namespaces[prefix]
	return namespace, local, found && namespace != "" && local != ""
}

// declaredElementNames scans the given schemas and returns, per target
// namespace, the local names of the global elements they declare. The map
// includes the parser's own synthetic schemas, which are part of the set
// staged for validation.
func declaredElementNames(schemas map[string][]byte) map[string]map[string]bool {
	declared := make(map[string]map[string]bool)
	for _, content := range schemas {
		doc, err := xmlquery.Parse(bytes.NewReader(content))
		if err != nil {
			continue
		}
		root := xmlquery.FindOne(doc, "//*[local-name()='schema']")
		if root == nil {
			continue
		}
		namespace := root.SelectAttr("targetNamespace")
		for c := root.FirstChild; c != nil; c = c.NextSibling {
			if c.Type != xmlquery.ElementNode || elementLocalName(c) != "element" {
				continue
			}
			name := c.SelectAttr("name")
			if name == "" {
				continue
			}
			if declared[namespace] == nil {
				declared[namespace] = make(map[string]bool)
			}
			declared[namespace][name] = true
		}
	}
	return declared
}

// xmlEscapeAttr escapes s for use as the value of a double-quoted XML
// attribute.
func xmlEscapeAttr(s string) string {
	return strings.NewReplacer(
		"&", "&amp;",
		`"`, "&quot;",
		"<", "&lt;",
		">", "&gt;",
	).Replace(s)
}
