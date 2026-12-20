#!/bin/bash
# Test script for the SOAP request validation example.
# Run this after starting the Imposter server in this directory.

set -u

URL="http://localhost:8080/pets/"
CONTENT_TYPE="application/soap+xml"
SOAP_ACTION="getPetById"

echo "Testing SOAP request validation example"
echo "======================================="
echo ""

# Function to make a SOAP request and display the result
make_request() {
  echo "$1"
  echo "-------------------------------------------------"
  echo ""
  curl -s -w "\nHTTP %{http_code}\n" -X POST "$URL" \
    -H "Content-Type: $CONTENT_TYPE" \
    -H "SOAPAction: $SOAP_ACTION" \
    -d "$2"
  echo ""
  echo ""
}

ENVELOPE_OPEN='<?xml version="1.0" encoding="UTF-8"?>
<env:Envelope xmlns:env="http://www.w3.org/2001/12/soap-envelope">
  <env:Header/>
  <env:Body>'
ENVELOPE_CLOSE='  </env:Body>
</env:Envelope>'

# --- Valid requests ---

make_request "1. Valid request - id is present and a number" \
  "$ENVELOPE_OPEN
    <getPetByIdRequest xmlns=\"urn:com:example:petstore\">
      <id>3</id>
    </getPetByIdRequest>
$ENVELOPE_CLOSE"

make_request "2. Valid request - optional owner element supplied" \
  "$ENVELOPE_OPEN
    <getPetByIdRequest xmlns=\"urn:com:example:petstore\">
      <id>3</id>
      <owner>Alex</owner>
    </getPetByIdRequest>
$ENVELOPE_CLOSE"

# --- Invalid requests (rejected with a SOAP fault because request: fail) ---

make_request "3. Invalid request - missing required id element" \
  "$ENVELOPE_OPEN
    <getPetByIdRequest xmlns=\"urn:com:example:petstore\"/>
$ENVELOPE_CLOSE"

make_request "4. Invalid request - id is not a number" \
  "$ENVELOPE_OPEN
    <getPetByIdRequest xmlns=\"urn:com:example:petstore\">
      <id>not-a-number</id>
    </getPetByIdRequest>
$ENVELOPE_CLOSE"

make_request "5. Invalid request - unexpected element" \
  "$ENVELOPE_OPEN
    <getPetByIdRequest xmlns=\"urn:com:example:petstore\">
      <id>3</id>
      <unexpected>oops</unexpected>
    </getPetByIdRequest>
$ENVELOPE_CLOSE"

echo "Testing complete."
echo "To see validation errors logged instead of rejected, start the server with:"
echo "  validation: request: log   (in imposter-config.yaml)"
