# SOAP Request Validation Example

This example demonstrates opt-in XSD request validation for the SOAP plugin.
Incoming requests are validated against the WSDL schema, in the same way the
OpenAPI plugin validates requests against its specification.

Validation is **off by default**. It is enabled with the `validation` block in
the configuration, and the `fail` behaviour rejects invalid requests with a SOAP
fault instead of serving them.

## Files

- `petstore.wsdl` - a WSDL 2.0 document whose schema is strict
  (`elementFormDefault="qualified"`), so its requests can be validated
- `imposter-config.yaml` - the Imposter configuration, enabling request validation

## Running the Example

1. Start Imposter in this directory (this will block the terminal):

   ```bash
   imposter
   ```

   Or from the parent directory:

   ```bash
   imposter soap/validation-example
   ```

2. In a new terminal, run the included test script to see valid and invalid
   requests in action:

   ```bash
   ./test-validation.sh
   ```

## Configuration

The `imposter-config.yaml` file enables request validation with the `fail`
behaviour:

```yaml
validation:
  request: fail
```

The behaviour options are:

| Behaviour | Effect |
|-----------|--------|
| `fail`   | Reject the request with a SOAP fault (HTTP 400) |
| `log`    | Log the validation errors, but serve the request as normal |
| `ignore` | Do not validate (the default when `validation` is unset) |

The default behaviour can also be set globally with the
`IMPOSTER_OPENAPI_VALIDATION_DEFAULT_BEHAVIOUR` environment variable.

## Valid Request

A request that matches the schema is served normally:

```bash
curl -X POST "http://localhost:8080/pets/" \
    -H 'Content-Type: application/soap+xml' \
    -H 'SOAPAction: getPetById' \
    -d '<?xml version="1.0" encoding="UTF-8"?>
        <env:Envelope xmlns:env="http://www.w3.org/2001/12/soap-envelope">
            <env:Header/>
            <env:Body>
                <getPetByIdRequest xmlns="urn:com:example:petstore">
                    <id>3</id>
                </getPetByIdRequest>
            </env:Body>
        </env:Envelope>'
```

Expected response (HTTP 200):

```xml
<?xml version="1.0" encoding="UTF-8"?>
<env:Envelope xmlns:env="http://www.w3.org/2001/12/soap-envelope">
    <env:Header/>
    <env:Body>
        <getPetByIdResponse xmlns="urn:com:example:petstore">
            <id>3</id>
            <name>Custom pet name</name>
        </getPetByIdResponse>
    </env:Body>
</env:Envelope>
```

## Invalid Requests

With the `fail` behaviour, a request that does not match the schema is rejected
with a SOAP fault (HTTP 400) describing the problem.

### Missing a required element

```bash
curl -X POST "http://localhost:8080/pets/" \
    -H 'Content-Type: application/soap+xml' \
    -H 'SOAPAction: getPetById' \
    -d '<?xml version="1.0" encoding="UTF-8"?>
        <env:Envelope xmlns:env="http://www.w3.org/2001/12/soap-envelope">
            <env:Header/>
            <env:Body>
                <getPetByIdRequest xmlns="urn:com:example:petstore"/>
            </env:Body>
        </env:Envelope>'
```

Expected response (HTTP 400):

```xml
<?xml version="1.0" encoding="UTF-8"?>
<env:Envelope xmlns:env="http://www.w3.org/2001/12/soap-envelope">
  <env:Body><env:Fault>
            <env:Code>
                <env:Value>env:Receiver</env:Value>
            </env:Code>
            <env:Reason>
                <env:Text>Request validation failed: element has no children, and the content model admits no sequence at all (at /getPetByIdRequest)</env:Text>
            </env:Reason>
        </env:Fault></env:Body>
</env:Envelope>
```

### A value of the wrong datatype

```bash
curl -X POST "http://localhost:8080/pets/" \
    -H 'Content-Type: application/soap+xml' \
    -H 'SOAPAction: getPetById' \
    -d '<?xml version="1.0" encoding="UTF-8"?>
        <env:Envelope xmlns:env="http://www.w3.org/2001/12/soap-envelope">
            <env:Header/>
            <env:Body>
                <getPetByIdRequest xmlns="urn:com:example:petstore">
                    <id>not-a-number</id>
                </getPetByIdRequest>
            </env:Body>
        </env:Envelope>'
```

Expected response (HTTP 400):

```xml
<?xml version="1.0" encoding="UTF-8"?>
<env:Envelope xmlns:env="http://www.w3.org/2001/12/soap-envelope">
  <env:Body><env:Fault>
            <env:Code>
                <env:Value>env:Receiver</env:Value>
            </env:Code>
            <env:Reason>
                <env:Text>Request validation failed: cvc-datatype-valid.1.2.1: &#34;not-a-number&#34; is not a valid xs:decimal (at /getPetByIdRequest/id)</env:Text>
            </env:Reason>
        </env:Fault></env:Body>
</env:Envelope>
```

### An unexpected element

```bash
curl -X POST "http://localhost:8080/pets/" \
    -H 'Content-Type: application/soap+xml' \
    -H 'SOAPAction: getPetById' \
    -d '<?xml version="1.0" encoding="UTF-8"?>
        <env:Envelope xmlns:env="http://www.w3.org/2001/12/soap-envelope">
            <env:Header/>
            <env:Body>
                <getPetByIdRequest xmlns="urn:com:example:petstore">
                    <id>3</id>
                    <unexpected>oops</unexpected>
                </getPetByIdRequest>
            </env:Body>
        </env:Envelope>'
```

Expected response (HTTP 400):

```xml
<?xml version="1.0" encoding="UTF-8"?>
<env:Envelope xmlns:env="http://www.w3.org/2001/12/soap-envelope">
  <env:Body><env:Fault>
            <env:Code>
                <env:Value>env:Receiver</env:Value>
            </env:Code>
            <env:Reason>
                <env:Text>Request validation failed: element {urn:com:example:petstore}unexpected is not permitted here; expected one of owner (at /getPetByIdRequest)</env:Text>
            </env:Reason>
        </env:Fault></env:Body>
</env:Envelope>
```

## Notes

- Document/literal requests are validated against the global element the WSDL
  declares for them. RPC/literal requests are also validated: the plugin
  synthesises a schema declaring the operation-named wrapper element and its
  message parts (per the WSDL 1.1 RPC wire format), since the WSDL itself does
  not declare that wrapper. RPC operations using encoded bodies (SOAP
  encoding) are not validated, as encoding is outside XSD.
- Any request shape with no declared element to validate against (for example
  a body naming an unknown operation) is skipped rather than rejected, so
  enabling validation cannot cause false rejections.
- For requests to validate, child elements must be namespace-qualified when the
  schema uses `elementFormDefault="qualified"` (as this example does). Requests
  that rely on the default (unqualified) form will be rejected.
- Validation is fail-soft: if the WSDL schemas cannot be compiled, a warning is
  logged and the mock continues to serve requests without validation.
- WS-SecurityPolicy requirements are not covered by XSD validation. In issue
  [#718](https://github.com/imposter-project/imposter/issues/718),
  `sp:EndorsingSupportingTokens` requires a SOAP `<Header>` through policy rather
  than the message schema. To enforce that requirement, use a request matcher
  with an XPath such as `//env:Header` (mapping `env` to the envelope namespace)
  and `operator: Exists`, or a JavaScript `script` step that inspects
  `request.body` and throws an error when the header is missing.
