package openapi

import (
	"os"
	"strings"

	"github.com/imposter-project/imposter-go/pkg/feature"
)

// Feature flags controlling how the underlying libopenapi document is
// constructed.
//
// File references default to on for local specifications, matching the
// historical behaviour of the JVM engine. Downloaded specifications require
// an explicit opt-in because their contents are untrusted.
//
// Remote references default to off: the JVM engine does allow them by
// default via setResolveFully(true), but outbound HTTP from a mock is
// undesirable in locked-down environments, so operators must opt in
// explicitly.
var (
	flagAllowFileRefs = feature.Register(feature.Flag{
		Name:        "openapi.allowFileRefs",
		EnvVar:      "IMPOSTER_OPENAPI_ALLOW_FILE_REFS",
		Default:     true,
		Description: "Allow OpenAPI $ref to resolve local file references. Downloaded specifications require an explicit true value.",
	})
	flagAllowRemoteRefs = feature.Register(feature.Flag{
		Name:        "openapi.allowRemoteRefs",
		EnvVar:      "IMPOSTER_OPENAPI_ALLOW_REMOTE_REFS",
		Default:     false,
		Description: "Allow OpenAPI $ref to resolve remote (http/https) references.",
	})
)

func fileReferencesAllowed(downloadedSpec bool) bool {
	if !downloadedSpec {
		return feature.Bool(flagAllowFileRefs)
	}
	return strings.EqualFold(strings.TrimSpace(os.Getenv(flagAllowFileRefs.EnvVar)), "true")
}
