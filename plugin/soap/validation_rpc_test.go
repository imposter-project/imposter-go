package soap

import (
	"bytes"
	"strings"
	"testing"

	"github.com/antchfx/xmlquery"
)

func mustParseXML(t *testing.T, s string) *xmlquery.Node {
	t.Helper()
	doc, err := xmlquery.Parse(strings.NewReader(s))
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

func TestRPCInputParts_Errors(t *testing.T) {
	const wsdlHead = `<definitions xmlns="http://schemas.xmlsoap.org/wsdl/"
              xmlns:tns="urn:com:example:petstore"
              xmlns:xs="http://www.w3.org/2001/XMLSchema"
              targetNamespace="urn:com:example:petstore">`

	tests := []struct {
		name    string
		doc     string
		message string // expected substring of the error
	}{
		{
			name: "part without name",
			doc: wsdlHead + `
	<message name="req"><part type="xs:int"/></message>
	<portType name="P"><operation name="op"><input message="tns:req"/></operation></portType>
</definitions>`,
			message: "no name",
		},
		{
			name: "part without element or type",
			doc: wsdlHead + `
	<message name="req"><part name="thing"/></message>
	<portType name="P"><operation name="op"><input message="tns:req"/></operation></portType>
</definitions>`,
			message: "neither an element nor a type",
		},
		{
			name: "part with unresolvable prefix",
			doc: wsdlHead + `
	<message name="req"><part name="thing" type="nope:int"/></message>
	<portType name="P"><operation name="op"><input message="tns:req"/></operation></portType>
</definitions>`,
			message: "cannot be resolved",
		},
		{
			name: "operation references two distinct input messages",
			doc: wsdlHead + `
	<message name="req1"><part name="a" type="xs:int"/></message>
	<message name="req2"><part name="b" type="xs:int"/></message>
	<portType name="P"><operation name="op"><input message="tns:req1"/></operation></portType>
	<portType name="Q"><operation name="op"><input message="tns:req2"/></operation></portType>
</definitions>`,
			message: "2 distinct input messages",
		},
		{
			name: "input message not defined",
			doc: wsdlHead + `
	<portType name="P"><operation name="op"><input message="tns:missing"/></operation></portType>
</definitions>`,
			message: "is not defined",
		},
		{
			name: "message without parts",
			doc: wsdlHead + `
	<message name="req"/>
	<portType name="P"><operation name="op"><input message="tns:req"/></operation></portType>
</definitions>`,
			message: "no parts",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := mustParseXML(t, tt.doc)
			namespaces := collectXMLNamespaces(doc)
			if _, err := rpcInputParts(doc, namespaces, "op"); err == nil {
				t.Fatal("expected an error")
			} else if !strings.Contains(err.Error(), tt.message) {
				t.Errorf("expected error containing %q, got: %v", tt.message, err)
			}
		})
	}
}

func TestRenderRPCWrapperSchema(t *testing.T) {
	parts := []rpcPart{
		{kind: rpcPartType, name: "minAge", namespace: xmlSchemaNamespace, local: "int"},
		{kind: rpcPartType, name: "pet", namespace: "urn:com:example:petstore", local: "petType"},
		{kind: rpcPartElement, name: "ref", namespace: "urn:com:example&other", local: "thing"},
	}
	schemaXML := string(renderRPCWrapperSchema("findPets", parts, "urn:com:example:petstore"))

	doc, err := xmlquery.Parse(bytes.NewReader([]byte(schemaXML)))
	if err != nil {
		t.Fatalf("rendered schema is not well-formed XML: %v\n%s", err, schemaXML)
	}
	root := xmlquery.FindOne(doc, "//*[local-name()='schema']")
	if root == nil {
		t.Fatalf("no schema root in: %s", schemaXML)
	}
	if got := root.SelectAttr("targetNamespace"); got != "urn:com:example:petstore" {
		t.Errorf("unexpected targetNamespace: %q", got)
	}

	// Every referenced namespace must be bound before use: built-ins to xs,
	// the target namespace to tns, and others to allocated nsN prefixes.
	wrapper := xmlquery.FindOne(doc, "//*[local-name()='element' and @name='findPets']")
	if wrapper == nil {
		t.Fatalf("no findPets element declaration in: %s", schemaXML)
	}
	declared := make(map[string]bool)
	for _, a := range root.Attr {
		if a.Name.Space == "xmlns" {
			declared[a.Name.Local] = true
		}
	}
	for _, want := range []string{"xs", "tns"} {
		if !declared[want] {
			t.Errorf("prefix %s not declared in: %s", want, schemaXML)
		}
	}
	if !strings.Contains(schemaXML, `xmlns:ns1="urn:com:example&amp;other"`) {
		t.Errorf("expected the foreign namespace to get an allocated, escaped prefix declaration in: %s", schemaXML)
	}

	// Element parts render as refs, type parts as inline declarations.
	if !strings.Contains(schemaXML, `ref="ns1:thing"`) {
		t.Errorf("expected the element part to render as a ref in: %s", schemaXML)
	}
	if !strings.Contains(schemaXML, `name="minAge" type="xs:int"`) {
		t.Errorf("expected the xs:int part to declare type xs:int in: %s", schemaXML)
	}
	if !strings.Contains(schemaXML, `name="pet" type="tns:petType"`) {
		t.Errorf("expected the target-namespace part to declare type tns:petType in: %s", schemaXML)
	}
}

func TestCollectXMLNamespaces_InconsistentPrefixDropped(t *testing.T) {
	doc := mustParseXML(t, `<root xmlns:a="urn:one"><child xmlns:a="urn:two" xmlns:b="urn:b"/><child xmlns:a="urn:one"/></root>`)
	namespaces := collectXMLNamespaces(doc)
	if _, ok := namespaces["a"]; ok {
		t.Error("expected the inconsistently bound prefix a to be dropped")
	}
	if namespaces["b"] != "urn:b" {
		t.Errorf("expected prefix b to be collected, got %q", namespaces["b"])
	}
}

func TestXMLEscapeAttr(t *testing.T) {
	if got, want := xmlEscapeAttr(`a&b<c>d"e`), "a&amp;b&lt;c&gt;d&quot;e"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
