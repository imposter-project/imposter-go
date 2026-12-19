# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [5.22.2] - 2026-12-19
### Changed
- build(deps): bump github.com/klauspost/compress from 1.18.7 to 1.20.2
- build(deps): bump go.opentelemetry.io/otel/trace from 1.44.0 to 1.47.0
- build(deps): bump the go-minor-and-patch group across 1 directory with 9 updates
- build(deps): update pyyaml requirement

### Fixed
- fix: confine directory responses to response directory
- fix: confine downloaded OpenAPI file references
- fix: correct security, path matching, rate limit and no-content bugs (#152)
- fix: enforce root security on system endpoints (#174)
- fix: isolate Redis store scan namespaces
- fix: prefer configured resources over generated fallbacks
- fix: prevent OIDC secrets appearing in logs
- fix: reject OIDC bcrypt hashes as passwords
- fix: reject unsafe WebSocket security merges

## [5.22.1] - 2026-12-13
### Changed
- build(deps): bump github.com/aws/aws-lambda-go from 1.54.0 to 1.55.0 in the go-minor-and-patch group
- build(deps): bump github.com/moby/go-archive from 0.2.0 to 0.3.0
- build(deps): bump go-minor-and-patch group with 3 updates
- build(deps): bump golang from 1.26 to 1.27 in /distro/all
- build(deps): bump golang from 1.26 to 1.27 in /distro/core
- build(deps): bump golang.org/x/crypto from 0.55.0 to 0.56.0 in the go-minor-and-patch group
- build(deps): bump google.golang.org/grpc from 1.82.1 to 1.83.1
- build(deps): bump google.golang.org/grpc from 1.83.1 to 1.83.2
- build(deps): bump release-tools/since in the github-actions group
- build(deps): bump the go-minor-and-patch group across 1 directory with 6 updates
- build(deps): bump the go-minor-and-patch group with 2 updates
- build(deps): bump the go-minor-and-patch group with 3 updates
- build(deps): bump the go-minor-and-patch group with 4 updates
- build(deps): bump the go-minor-and-patch group with 6 updates
- ci: take Go version from go.mod instead of a fixed pin
- ci: validate OpenSpec specs
- docs: add CLA and license
- docs: add OpenSpec specs for existing capabilities
- docs: correct DynamoDB table variable in rate limiting guide
- docs: correct config directory and OIDC signing defaults

## [5.22.0] - 2026-12-13
### Added
- feat: load external plugins bundled in the Lambda deployment package (#142)

### Fixed
- fix: add CA certificates to scratch images for outbound TLS

## [5.21.3] - 2026-07-30
### Changed
- ci: link to getting started
- test: cover store, exchange, template and matcher core logic

### Fixed
- fix: treat response configuration as defaults for script-set values

## [5.21.2] - 2026-07-27
### Changed
- build(deps): bump github.com/antchfx/xpath
- build(deps): bump google.golang.org/grpc from 1.67.0 to 1.82.1
- ci: populate release body from changelog extract (#105)
- ci: run workflow on develop branch
- docs: update human and agent guidance

### Fixed
- fix: respect server base path in OIDC server (#101)
- fix: respect server base path in swagger UI and WSDL viewer URLs (#103)

## [5.21.1] - 2026-07-24
### Changed
- build(deps): bump the github-actions group with 3 updates
- build(deps): bump the go-minor-and-patch group with 2 updates

### Fixed
- fix: preserve query, body, headers and cookies in Lambda adapter (#99)

## [5.21.0] - 2026-07-14
### Added
- feat: merge split websocket configs onto one connection (#95)

### Fixed
- fix: replace startup panics with clean error messages (#94)

## [5.20.0] - 2026-07-14
### Added
- feat: add WebSocket plugin and scheduled tasks (#88)

### Changed
- docs: move OpenClaw example to examples repo; keep echo in-repo (#93)
- docs: reference 'native' engine type

## [5.19.3] - 2026-07-13
### Changed
- build(deps): bump the go-minor-and-patch group across 1 directory with 6 updates
- ci: mint plugin-repo token via github app instead of pat

### Fixed
- fix(oidc): normalise path prefix and guard issuer consistency (#90)

## [5.19.2] - 2026-07-13
### Changed
- build(deps): bump actions/checkout in the github-actions group
- build(deps): bump github.com/pb33f/libopenapi and libopenapi-validator
- build(deps): bump github.com/pb33f/libopenapi from 0.38.4 to 0.38.5 in the go-minor-and-patch group
- build(deps): bump go.yaml.in/yaml/v4 from 4.0.0-rc.5 to 4.0.0-rc.6
- build(deps): bump the go-minor-and-patch group across 1 directory with 2 updates
- build(deps): bump the go-minor-and-patch group across 1 directory with 3 updates
- build(deps): bump the go-minor-and-patch group with 2 updates
- ci: target dependabot PRs at develop branch
- test(oidc): add discovery issuer prefix test
- test: add integration tests for DynamoDB and Redis stores (#79)

### Fixed
- fix(oidc): add path prefix to discovery issuer

## [5.19.0] - 2026-06-04
### Added
- feat: add passthrough/proxy support to upstream services
- feat: log upstream calls during passthrough

### Changed
- build(deps): bump the github-actions group with 2 updates (#73)
- build(deps): bump the go-minor-and-patch group across 1 directory with 4 updates (#70)
- build(deps): bump the go-minor-and-patch group with 3 updates (#76)
- docs: add REST passthrough example
- docs: list grpc example

### Fixed
- fix: apply basePath to interceptor paths
- fix: emit log message for continuing interceptors
- fix: populate formParams from multipart/form-data requests (#67)

## [5.18.0] - 2026-05-21
### Added
- feat: add config-level variables under 'vars' section (#69)

### Changed
- build(deps): bump go-minor-and-patch group
- build(deps): bump pyyaml and jsonschema in validate_config tool
- ci: use native ARM runners for multi-arch Docker builds (#60)

## [5.17.2] - 2026-04-24
### Changed
- build(deps): bump golang in /distro/all in the docker-images group (#39)
- build(deps): bump golang in /distro/core in the docker-images group (#41)
- build(deps): bump the go-minor-and-patch group across 1 directory with 12 updates (#61)
- build(deps): update Go dependencies and Docker base images
- ci: push docker images and publish plugins before creating release
- ci: update Go version to 1.25 in CI workflow

## [5.17.1] - 2026-04-06
### Changed
- docs: link to gRPC documentation
- refactor: align version argument to imposter-cli expectations

## [5.17.0] - 2026-04-05
### Added
- feat(soap): support RPC-style WSDL documents (#57)
- feat: add gRPC mock plugin (#45)

### Changed
- docs: describe OpenAPI external reference configuration

## [5.16.0] - 2026-04-05
### Added
- feat(feature): introduce flag registry and migrate existing toggles (#55)
- feat(openapi): support external schema resolution (#54)

## [5.15.0] - 2026-04-05
### Added
- feat(awslambda): encode binary responses as base64
- feat: add http/2 support; h2 and h2c and TLS (#52)

### Changed
- refactor: quieten plugin capability log
- refactor: use common request processing pipeline (#51)

## [5.14.5] - 2026-04-04
### Changed
- ci: bump runner size

### Fixed
- fix: treat matched resources as handled even without response block (#50)

## [5.14.4] - 2026-04-04
### Changed
- ci: use dynamic version in Docker image tags for beta builds (#49)

## [5.14.3] - 2026-04-04
### Changed
- build: add debug plugin build target
- chore: add imposter binary to gitignore
- refactor: make processResponse less chatty

### Fixed
- fix: default capture store to "request" when not specified (#48)

## [5.14.2] - 2026-03-31
### Changed
- refactor: skip logging duplicate plugin timestamp field
- refactor: use go-wsdl-parser for WSDL parsing (#46)

## [5.14.1] - 2026-03-31
### Changed
- build(deps): bump the github-actions group across 1 directory with 2 updates (#44)
- build: add convenience target to run with plugins
- chore(deps): bump github actions versions
- refactor: bridge plugin logs to main logger

## [1.13.2] - 2026-03-27
### Changed
- docs: use imposter-cli for example
- docs: use imposter-cli for oidc example

### Fixed
- fix: add markdown (.md) content type inference when serving files (#43)

## [1.13.1] - 2026-03-26
### Changed
- ci: add dependabot configuration (#38)

### Fixed
- fix: move Setpgid to build-tagged file for Windows compatibility
- fix: only start external plugins referenced in config

## [1.13.0] - 2026-03-26
### Added
- feat: add fake data external plugin for generating synthetic mock data (#34)

### Changed
- docs: add example for fake-data plugin

## [1.12.0] - 2026-03-24
### Added
- feat: add script support for config.dir and env

## [1.11.0] - 2026-03-20
### Added
- feat: add WSDL Web plugin for interactive SOAP/WSDL documentation (#35)

## [1.10.0] - 2026-03-08
### Added
- feat(oidc): allow path prefix to be configured

### Changed
- refactor(oidc): externalise templates

### Fixed
- fix(oidc): nest discovery and jwks endpoints under path prefix
- fix(openapi): handle wildcard accept header

## [1.9.1] - 2026-02-26
### Fixed
- fix: fix OpenAPI Accept header matching to allow requests without Accept header (#31)

## [1.9.0] - 2026-02-26
### Added
- feat: adds logout endpoint to OIDC plugin (#29)

### Changed
- refactor: improves logging of plugin handle check

## [1.8.0] - 2025-10-12
### Added
- feat(openapi): allow external $refs (#26)

## [1.7.0] - 2025-10-09
### Added
- feat: support OpenAPI 3.1 specs in Swagger UI.

### Changed
- refactor: log method and path of request handled by external plugin.

## [1.6.1] - 2025-08-24
### Changed
- ci: validate example configs on push.
- refactor: improve OIDC server plugin error logging.

### Fixed
- fix: align OIDC discovery document ID token alg to spec.
- fix: align config schemas to data model.
- fix: continue handler loop if plugin does not handle request.

## [1.6.0] - 2025-08-23
### Added
- feat: support both client_secret_post and client_secret_basic on OIDC server plugin token endpoint.

## [1.5.2] - 2025-08-22
### Fixed
- fix: requested plugins should check for uniqueness.

## [1.5.1] - 2025-08-22
### Changed
- refactor: only load external plugins requested by config files.

## [1.5.0] - 2025-08-22
### Added
- feat: add support for loading OIDC configuration from plugin config block.
- feat: adds OIDC server plugin.
- feat: allows RS256 secret to be set in oidc-server plugin config.
- feat: allows external plugins to be referenced by config files.
- feat: support HS256 in oidc-server plugin.
- feat: supports multiple documents in YAML config files.

### Changed
- refactor: OIDC config should load from raw YAML bytes.
- refactor: aligns JWKS endpoint to common value for RFC 7517 documents.
- refactor: enable swagger-ui plugin via config file.
- refactor: improves request trace logging.
- refactor: pass query to plugins.
- test: improves coverage of OIDC server plugin.

### Fixed
- fix: correctly parse form body in oidc-server plugin.

## [1.4.1] - 2025-08-20
### Changed
- refactor: moves configdir to config model.

## [1.4.0] - 2025-07-25
### Added
- feat: add server URL to served OpenAPI specs.
- feat: inject server URL into OpenAPI specs.

### Changed
- refactor: pass server URL to plugin during init.
- refactor: skip setting content type for empty body.
- test: add time skew in example generation assertion.

### Fixed
- fix: graceful shutdown and cleanup for external plugins. (#24)

## [1.3.6] - 2025-07-15
### Changed
- ci: prefix 'v' in plugin releases.

## [1.3.5] - 2025-07-15
### Changed
- refactor(swaggerui): redirect empty path to spec path.

## [1.3.4] - 2025-07-14
### Changed
- build: adds 'all' docker distro bundling plugins.
- ci: increase timeout for dry-run and docker jobs.

## [1.3.3] - 2025-07-14
### Changed
- ci: bumps runner sizes for release and dry run jobs.
- ci: push docker images to registry on release.
- ci: sets job timeouts.
- ci: strip v prefix when determining plugin version.

## [1.3.2] - 2025-07-13
### Changed
- refactor: retain discovered plugin path instead of calculating it.

## [1.3.1] - 2025-07-13
### Changed
- ci: adds windows runner to job matrix.
- ci: broadens branch trigger pattern.
- test: normalise file paths to use the current OS's path separator.

### Fixed
- fix: add conditional for building Windows plugin executables.
- fix: correctly determine plugin name and path on windows.
- fix: normalise auto base path separators to URL format.
- fix: use urlpath for joining basePath in resource paths.

## [1.3.0] - 2025-07-07
### Added
- feat: search versioned subdirectory for plugins.

## [1.2.4] - 2025-07-01
### Changed
- refactor: plugin responses can set response file base directory.

### Fixed
- fix: support mixed parameters in path matcher.

## [1.2.3] - 2025-06-29
### Changed
- build: use consistent binary naming inside plugin archives.

## [1.2.2] - 2025-06-29
### Changed
- build: switch platform to use underscores.

## [1.2.1] - 2025-06-29
### Changed
- build: align architecture to imposter-cli and plugins.
- build: compress plugin release assets.

## [1.2.0] - 2025-06-28
### Added
- feat: external plugins (#20)

### Changed
- build: add production build target.
- chore: ignore tool config.
- docs: document rate limiting configuration and usage.
- docs: link to rate limiting.

## [1.1.0] - 2025-06-19
### Added
- feat: add concurrency limit support with custom rate limiting responses. (#19)

## [1.0.0] - 2025-06-19
### Changed
- build(deps): bump golang.org/x/net from 0.36.0 to 0.38.0
- chore(deps): update direct dependencies to latest.
- docs: list failure and delay simulation.
- docs: moves more documentation into docs dir.

### Other
- docs!: stable release.

## [0.30.0] - 2025-06-17
### Added
- feat: adds more log levels to script console.
- feat: make random generator functions available to scripts.

### Changed
- refactor: moves step logic into subpackages.

## [0.29.0] - 2025-06-16
### Added
- feat: add TTL support for in-memory store with automatic key expiration.

### Changed
- docs: document environment variables.
- refactor: align environment variable names for DynamoDB store with other stores.
- refactor: use in-memory store for request store.

## [0.28.1] - 2025-06-13
### Changed
- refactor: remove default expiration in Redis store.

## [0.28.0] - 2025-05-07
### Added
- feat: matched resources and interceptors can log a (templated) string.

### Changed
- test: use exchange object to minimise request args.

### Fixed
- fix: exit with nonzero status if no config files are found.

## [0.27.2] - 2025-04-18
### Changed
- refactor: introduce BaseResource to unify resource structure.

## [0.27.1] - 2025-04-15
### Changed
- chore(deps): bumps github.com/outofcoffee/go-xml-example-generator to v0.4.2.

## [0.27.0] - 2025-04-10
### Added
- feat(openapi): implement spec file resolution and remote retrieval.

## [0.26.0] - 2025-04-10
### Added
- feat: allows validation failure behaviour to be configured.
- feat: support request validation for OpenAPI specs.

### Changed
- docs: adds validation example project.

## [0.25.2] - 2025-04-09
### Changed
- build(deps): bump golang.org/x/net from 0.33.0 to 0.36.0 (#14)

## [0.25.1] - 2025-03-04
### Fixed
- fix: build system.server.url placeholder from server port.

## [0.25.0] - 2025-03-04
### Added
- feat: add CORS handling support.
- feat: support converting legacy colon-style paths to OpenAPI format.

## [0.24.2] - 2025-03-03
### Fixed
- fix: JSONPath should return nil for nonexistent key.

## [0.24.1] - 2025-02-26
### Fixed
- fix: aligns store API responses to original implementation.

## [0.24.0] - 2025-02-25
### Added
- feat: supports withFile, withDelay, withDelayRange and withFailure in scripts.

## [0.23.2] - 2025-02-22
### Fixed
- fix: legacy root resource shouldn't change resource index.
- fix: resolve openapi spec files relative to config file.

## [0.23.1] - 2025-02-18
### Changed
- refactor: improve efficiency of legacy config transformation.
- refactor: simplify legacy config detection.

### Fixed
- fix: legacy config converter should preserve more properties.

## [0.23.0] - 2025-02-18
### Added
- feat: support legacy withData script function.

### Changed
- refactor: use go style for store handler logging.
- refactor: use logger package in store handler.
- test: adds conformance script.

### Fixed
- fix: legacy config converter should preserve response properties.
- fix: support legacy staticData response property.

## [0.22.1] - 2025-02-14
### Changed
- refactor: removes unneeded creation of in-memory store provider.

## [0.22.0] - 2025-02-14
### Added
- feat: include form params in script request context.
- feat: include path params in script request context.

### Changed
- docs: all step types are supported.
- refactor: moves request store handling into store package.
- refactor: supports 'js' as script step lang.

### Fixed
- fix: path params extraction should use request matcher.

## [0.21.1] - 2025-02-10
### Fixed
- fix: legacy config detector should check for scriptFile.

## [0.21.0] - 2025-02-10
### Added
- feat: script steps mutate response state.
- feat: transforms legacy scriptFile config to steps.

## [0.20.0] - 2025-02-09
### Added
- feat: adds remote step support.
- feat: adds script step support.
- feat: adds steps execution skeleton.
- feat: adds steps model and example.

### Changed
- docs: steps and JS scripts are supported.
- refactor: adds exchange to wrap request context.
- refactor: format model.

## [0.19.1] - 2025-02-07
### Changed
- ci: excludes release commit messages from release notes.
- refactor: moves capture config out of request matcher.
- refactor: moves some packages out of internal.

## [0.19.0] - 2025-02-04
### Added
- feat: switches request matcher regex engine to github.com/dlclark/regexp2.

## [0.18.1] - 2025-02-04
### Changed
- docs: setting example name is supported.

### Fixed
- fix: discount negative matches and prefer non-runtime-generated resources.

## [0.18.0] - 2025-02-03
### Added
- feat(openapi): supports setting response example by name.

### Changed
- refactor(soap): preserve response status, delay and failure if fault set.

## [0.17.5] - 2025-01-31
### Changed
- refactor: response file/content handling shouldn't update config.

## [0.17.4] - 2025-01-31
### Changed
- docs: expand testing instructions.
- refactor: handler passes standard response processor to plugin.

## [0.17.3] - 2025-01-30
### Changed
- refactor(openapi): moves response lookup into operation.

## [0.17.2] - 2025-01-30
### Changed
- refactor(openapi): makes response example generation lazy.
- refactor(soap): makes response example generation lazy.
- refactor: adds response trace logging.

## [0.17.1] - 2025-01-30
### Changed
- refactor(soap): improves logging when failing to parse request.

## [0.17.0] - 2025-01-30
### Added
- feat(openapi): return example headers from spec.

### Changed
- test: improves coverage of openapi utils.

### Fixed
- fix(openapi): improves example coercion.

## [0.16.1] - 2025-01-30
### Changed
- docs: composite and XSD type WSDL messages are supported.
- docs: updates CLI link.

### Fixed
- fix: always prepend security interceptors.

## [0.16.0] - 2025-01-29
### Added
- feat(soap): generate synthetic schema for non-element messages.

### Changed
- test: improves coverage of utils.
- test: moves xpath assertions into table.

### Fixed
- fix(soap): improves namespace prefixing for synthetic schemas.
- fix(soap): synthetic schemas should import dependencies.

## [0.15.4] - 2025-01-23
### Changed
- build: creates placeholder directories in Docker image.

### Fixed
- fix: ignore invalid message parts attribute.

## [0.15.3] - 2025-01-23
### Changed
- build: disables cgo in Docker build.

## [0.15.2] - 2025-01-23
### Changed
- refactor: startup log should print version.

## [0.15.1] - 2025-01-23
### Changed
- docs: adds CLI instructions.
- docs: describes recommended approach.
- docs: fully qualify releases URL.
- docs: improves usage instructions.
- docs: indicate version is required when using the CLI.
- docs: provides example for version argument.
- test: moves model tests to separate file.

### Fixed
- fix: resolve preloaded store file paths relative to config file.

## [0.15.0] - 2025-01-22
### Added
- feat(soap): adds message part filtering.
- feat(soap): adds support for message part parsing.

### Changed
- test(soap): merges SOAP 1.1 and 1.2 fault tests.
- test(soap): run against all 3 supported WSDL/SOAP version combinations.

## [0.14.1] - 2025-01-20
### Changed
- docs: adds more metrics to performance results.
- docs: adds performance test results.
- docs: dir responses are supported.
- refactor: normalises file path before building response.
- refactor: normalises response file path and store preload file path.

## [0.14.0] - 2025-01-20
### Added
- feat: supports directory response and wildcard paths.

### Changed
- docs: links to pending issues.
- docs: updates supported features and adds usage.

## [0.13.1] - 2025-01-19
### Changed
- docs: removes duplicate changelog entry.
- refactor(openapi): improves JSON schema example rendering.
- refactor(openapi): improves object example rendering.

## [0.13.0] - 2025-01-18
### Added
- feat(openapi): gather more media types from swagger examples.
- feat(openapi): implements schema example generator.
- feat(openapi): supports OAS3 server paths and swagger basepath.
- feat: adds schema support for anyOf, oneOf and allOf.
- feat: support multiple config dirs.

### Changed
- docs: removes old schema.
- docs: removes some completed items.
- refactor(openapi): be defensive around schemas/components in specs.
- refactor(soap): improves WSDL parser logging.
- refactor: improves example YAML node marshalling.
- refactor: infer schema type from properties if unset.
- refactor: remove unused script.
- test: improves coverage of OAS2 handler.
- test: improves coverage of OAS3 handler.

## [0.12.1] - 2025-01-17
### Fixed
- fix: Resolve preload file paths relative to config file.

## [0.12.0] - 2025-01-17
### Added
- feat(openapi): adds OAS parser.
- feat(openapi): augment config from OpenAPI spec.
- feat(openapi): prepopulates responses for status codes and matching media types.
- feat(openapi): supports OAS2 and OAS3.
- feat: adds boilerplate for openapi plugin.
- feat: skeleton for OpenAPI parser.

### Changed
- refactor(soap): improves augmentation logging.

## [0.11.1] - 2025-01-16
### Changed
- build: adds fmt target.
- build: don't run tests in verbose mode by default.
- refactor: moves matcher unmarshaller to model.

### Fixed
- fix: HTTP method comparison should fold case.

## [0.11.0] - 2025-01-16
### Added
- feat: supports JSONPath and XPath template queries.

## [0.10.1] - 2025-01-15
### Changed
- refactor(soap): removes unneeded matcher types.

### Fixed
- fix(soap): correct single body matcher unmarshalling.
- fix(soap): removes duplicate file and path prefixing.

## [0.10.0] - 2025-01-15
### Added
- feat(soap): adds support for fault generation.

### Changed
- refactor(soap): removes redundant op lookup.

## [0.9.2] - 2025-01-14
### Changed
- refactor(soap): improves 404 resource list.

### Fixed
- fix(soap): fail if a non-matching SOAPAction is specified in the request.

## [0.9.1] - 2025-01-14
### Fixed
- fix: input element namespace should use schema targetNamespace.

## [0.9.0] - 2025-01-14
### Added
- feat: adds XSD base types to schema type system.

## [0.8.1] - 2025-01-13
### Fixed
- fix: processed schemas should inherit ancestor namespace prefixes.

## [0.8.0] - 2025-01-12
### Added
- feat(soap): improves WSDL message parsing.
- feat: adds XML example generator.
- feat: improves SOAP response example generation.

### Changed
- refactor(soap): moves WSDL parser logic into separate files.

### Fixed
- fix: WSDL 2 parser should look up interface operation from binding ref.

## [0.7.0] - 2025-01-08
### Added
- feat(wsdl): prepopulate responses based on WSDL.
- feat: logs start up time.
- feat: supports more legacy format fields.

### Changed
- docs: splits legacy and current schema files.
- refactor: generalises capture signature to support interceptors.
- refactor: improves failed handler logging.
- refactor: lambda init should be conditional on runtime.
- refactor: moves configuration parsing earlier in lifecycle.

### Fixed
- fix(soap): check all attributes of root element to determine WSDL version.

## [0.6.1] - 2025-01-06
### Changed
- build: removes unsupported install flag.

### Fixed
- fix: request header property should be 'requestHeaders'.

## [0.6.0] - 2025-01-06
### Added
- feat: adds anyOf expression matcher.

### Changed
- docs: adds example for security config.
- refactor: improves expression matcher config naming.
- refactor: switches transformed security interceptors to anyOf expressions.

### Fixed
- fix: improves SOAP version namespace validation.

## [0.5.0] - 2025-01-05
### Added
- feat: transforms security blocks into interceptors.

### Changed
- build: adds since config.
- test: adds delay tolerance to more unit test conditions.

## [0.4.1] - 2025-01-05
### Changed
- test: adds delay tolerance to unit test.

## [0.4.0] - 2025-01-05
### Added
- feat: adds 'evals' matcher.

### Changed
- test: improves coverage for legacy config.
- test: splits matcher tests.

## [0.3.0] - 2025-01-04
### Added
- feat: adds config file schema and validator.
- feat: adds support for legacy config format.

## [0.2.0] - 2025-01-03
### Added
- feat: supports system XML namespaces.

### Changed
- docs: fixes JSONPath and XPath example configs.
- docs: improves release template.

## [0.1.2] - 2025-01-03
### Changed
- build: aligns binary name and build tags.
- docs: fixes example path.
- docs: improves installation instructions.

## [0.1.1] - 2025-01-03
### Changed
- ci: goreleaser should set internal version.

## [0.1.0] - 2025-01-03
### Added
- feat: adds SOAP plugin.
- feat: adds basepath and auto base path.
- feat: adds capture.
- feat: adds dynamodb store.
- feat: adds failure simulation.
- feat: adds interceptors.
- feat: adds multiple body matchers.
- feat: adds redis store.
- feat: adds request store.
- feat: adds response templating.
- feat: adds rich 'not found' page.
- feat: adds status endpoint.
- feat: adds store REST API.
- feat: adds stores.
- feat: adds test target to Makefile.
- feat: allows capture to be disabled.
- feat: default to 200 status if not set.
- feat: implements TTL in dynamodb store.
- feat: improves request logging.
- feat: infer content type from response file extension if none set.
- feat: match form params.
- feat: match most specific resource.
- feat: match path params.
- feat: support trailing wilrdcards.
- feat: supports .imposterignore files.
- feat: supports XML namespaces in XPath.
- feat: supports advanced matchers.
- feat: supports default values in templates.
- feat: supports delay simulation.
- feat: supports dynamic item names.
- feat: supports method template placeholder.
- feat: supports recursive config scan.
- feat: supports response headers.
- feat: supports static environment variable substitution.
- feat: supports store key prefix.
- feat: takes config path as command line arg.

### Changed
- build: adds build, install, and run targets.
- build: adds coverage targets.
- build: aligns module name to repo.
- build: bumps go version to 1.23.
- build: don't exclude go.sum.
- build: exclude vscode launch config.
- ci: adds actions workflow.
- ci: adds badge.
- ci: adds goreleaser config.
- docs: adds TODO.
- docs: adds template example.
- docs: improves examples.
- docs: improves lambda example.
- docs: moves config example to examples dir.
- docs: updates getting started.
- docs: updates readme.
- refactor: adds type alias for request store.
- refactor: check all plugins for matches.
- refactor: consolidates request matching across plugins.
- refactor: consolidating Lambda and HTTP server initialisation.
- refactor: deduplicates body matching.
- refactor: generalises store preload.
- refactor: handle store API via main handler.
- refactor: improves type safety of matchers.
- refactor: localise codebase.
- refactor: moves config load to config package.
- refactor: moves plugins to plugin package.
- refactor: moves response logic to separate package.
- refactor: preserves separation between multiple configurations.
- refactor: replaces deprecated ioutil functions.
- refactor: reuses common response logic between plugins.
- refactor: shares common interceptor logic.
- refactor: standardises logging using logger package.
- refactor: switches JSONPath to use github.com/PaesslerAG/jsonpath.
- refactor: unify request handling across REST and SOAP plugins.
- test: fix soap handling non-POST methods.
- test: improves coverage for capture.
- test: improves coverage for common adapter logic.
- test: improves coverage for template.
- test: improves coverage of config package.
- test: improves coverage of matcher package.
- test: improves coverage of response package.
- test: improves coverage of status endpoint.
- test: improves coverage of store package.
- test: improves coverage of wsdl parser.
- test: improves integration test.
- test: improves store coverage.

### Fixed
- fix: capture blocks should be enabled by default.
- fix: interceptors should check SOAP match criteria.

### Other
- adds AWS lambda support.
- initial commit.

## [5.19.1] - 2026-07-13
### Changed
- build(deps): bump actions/checkout in the github-actions group
- build(deps): bump github.com/pb33f/libopenapi and libopenapi-validator
- build(deps): bump github.com/pb33f/libopenapi from 0.38.4 to 0.38.5 in the go-minor-and-patch group
- build(deps): bump go.yaml.in/yaml/v4 from 4.0.0-rc.5 to 4.0.0-rc.6
- build(deps): bump the go-minor-and-patch group across 1 directory with 2 updates
- build(deps): bump the go-minor-and-patch group across 1 directory with 3 updates
- build(deps): bump the go-minor-and-patch group with 2 updates
- ci: target dependabot PRs at develop branch
- test: add integration tests for DynamoDB and Redis stores (#79)

## [5.19.0] - 2026-06-04
### Added
- feat: add passthrough/proxy support to upstream services
- feat: log upstream calls during passthrough

### Changed
- build(deps): bump the github-actions group with 2 updates (#73)
- build(deps): bump the go-minor-and-patch group across 1 directory with 4 updates (#70)
- build(deps): bump the go-minor-and-patch group with 3 updates (#76)
- docs: add REST passthrough example
- docs: list grpc example

### Fixed
- fix: apply basePath to interceptor paths
- fix: emit log message for continuing interceptors
- fix: populate formParams from multipart/form-data requests (#67)

## [5.18.0] - 2026-05-21
### Added
- feat: add config-level variables under 'vars' section (#69)

### Changed
- build(deps): bump go-minor-and-patch group
- build(deps): bump pyyaml and jsonschema in validate_config tool
- ci: use native ARM runners for multi-arch Docker builds (#60)

## [5.17.2] - 2026-04-24
### Changed
- build(deps): bump golang in /distro/all in the docker-images group (#39)
- build(deps): bump golang in /distro/core in the docker-images group (#41)
- build(deps): bump the go-minor-and-patch group across 1 directory with 12 updates (#61)
- build(deps): update Go dependencies and Docker base images
- ci: push docker images and publish plugins before creating release
- ci: update Go version to 1.25 in CI workflow

## [5.17.1] - 2026-04-06
### Changed
- docs: link to gRPC documentation
- refactor: align version argument to imposter-cli expectations

## [5.17.0] - 2026-04-05
### Added
- feat(soap): support RPC-style WSDL documents (#57)
- feat: add gRPC mock plugin (#45)

### Changed
- docs: describe OpenAPI external reference configuration

## [5.16.0] - 2026-04-05
### Added
- feat(feature): introduce flag registry and migrate existing toggles (#55)
- feat(openapi): support external schema resolution (#54)

## [5.15.0] - 2026-04-05
### Added
- feat(awslambda): encode binary responses as base64
- feat: add http/2 support; h2 and h2c and TLS (#52)

### Changed
- refactor: quieten plugin capability log
- refactor: use common request processing pipeline (#51)

## [5.14.5] - 2026-04-04
### Changed
- ci: bump runner size

### Fixed
- fix: treat matched resources as handled even without response block (#50)

## [5.14.4] - 2026-04-04
### Changed
- ci: use dynamic version in Docker image tags for beta builds (#49)

## [5.14.3] - 2026-04-04
### Changed
- build: add debug plugin build target
- chore: add imposter binary to gitignore
- refactor: make processResponse less chatty

### Fixed
- fix: default capture store to "request" when not specified (#48)

## [5.14.2] - 2026-03-31
### Changed
- refactor: skip logging duplicate plugin timestamp field
- refactor: use go-wsdl-parser for WSDL parsing (#46)

## [5.14.1] - 2026-03-31
### Changed
- build(deps): bump the github-actions group across 1 directory with 2 updates (#44)
- build: add convenience target to run with plugins
- chore(deps): bump github actions versions
- refactor: bridge plugin logs to main logger

## [5.14.0] - 2026-03-28
### Changed
- build: bump version to 5.x to align with project

## [1.13.2] - 2026-03-27
### Changed
- docs: use imposter-cli for example
- docs: use imposter-cli for oidc example

### Fixed
- fix: add markdown (.md) content type inference when serving files (#43)

## [1.13.1] - 2026-03-26
### Changed
- ci: add dependabot configuration (#38)

### Fixed
- fix: move Setpgid to build-tagged file for Windows compatibility
- fix: only start external plugins referenced in config

## [1.13.0] - 2026-03-26
### Added
- feat: add fake data external plugin for generating synthetic mock data (#34)

### Changed
- docs: add example for fake-data plugin

## [1.12.0] - 2026-03-24
### Added
- feat: add script support for config.dir and env

## [1.11.0] - 2026-03-20
### Added
- feat: add WSDL Web plugin for interactive SOAP/WSDL documentation (#35)

## [1.10.0] - 2026-03-08
### Added
- feat(oidc): allow path prefix to be configured

### Changed
- refactor(oidc): externalise templates

### Fixed
- fix(oidc): nest discovery and jwks endpoints under path prefix
- fix(openapi): handle wildcard accept header

## [1.9.1] - 2026-02-26
### Fixed
- fix: fix OpenAPI Accept header matching to allow requests without Accept header (#31)

## [1.9.0] - 2026-02-26
### Added
- feat: adds logout endpoint to OIDC plugin (#29)

### Changed
- refactor: improves logging of plugin handle check

## [1.8.0] - 2025-10-12
### Added
- feat(openapi): allow external $refs (#26)

## [1.7.0] - 2025-10-09
### Added
- feat: support OpenAPI 3.1 specs in Swagger UI.

### Changed
- refactor: log method and path of request handled by external plugin.

## [1.6.1] - 2025-08-24
### Changed
- ci: validate example configs on push.
- refactor: improve OIDC server plugin error logging.

### Fixed
- fix: align OIDC discovery document ID token alg to spec.
- fix: align config schemas to data model.
- fix: continue handler loop if plugin does not handle request.

## [1.6.0] - 2025-08-23
### Added
- feat: support both client_secret_post and client_secret_basic on OIDC server plugin token endpoint.

## [1.5.2] - 2025-08-22
### Fixed
- fix: requested plugins should check for uniqueness.

## [1.5.1] - 2025-08-22
### Changed
- refactor: only load external plugins requested by config files.

## [1.5.0] - 2025-08-22
### Added
- feat: add support for loading OIDC configuration from plugin config block.
- feat: adds OIDC server plugin.
- feat: allows RS256 secret to be set in oidc-server plugin config.
- feat: allows external plugins to be referenced by config files.
- feat: support HS256 in oidc-server plugin.
- feat: supports multiple documents in YAML config files.

### Changed
- refactor: OIDC config should load from raw YAML bytes.
- refactor: aligns JWKS endpoint to common value for RFC 7517 documents.
- refactor: enable swagger-ui plugin via config file.
- refactor: improves request trace logging.
- refactor: pass query to plugins.
- test: improves coverage of OIDC server plugin.

### Fixed
- fix: correctly parse form body in oidc-server plugin.

## [1.4.1] - 2025-08-20
### Changed
- refactor: moves configdir to config model.

## [1.4.0] - 2025-07-25
### Added
- feat: add server URL to served OpenAPI specs.
- feat: inject server URL into OpenAPI specs.

### Changed
- refactor: pass server URL to plugin during init.
- refactor: skip setting content type for empty body.
- test: add time skew in example generation assertion.

### Fixed
- fix: graceful shutdown and cleanup for external plugins. (#24)

## [1.3.6] - 2025-07-15
### Changed
- ci: prefix 'v' in plugin releases.

## [1.3.5] - 2025-07-15
### Changed
- refactor(swaggerui): redirect empty path to spec path.

## [1.3.4] - 2025-07-14
### Changed
- build: adds 'all' docker distro bundling plugins.
- ci: increase timeout for dry-run and docker jobs.

## [1.3.3] - 2025-07-14
### Changed
- ci: bumps runner sizes for release and dry run jobs.
- ci: push docker images to registry on release.
- ci: sets job timeouts.
- ci: strip v prefix when determining plugin version.

## [1.3.2] - 2025-07-13
### Changed
- refactor: retain discovered plugin path instead of calculating it.

## [1.3.1] - 2025-07-13
### Changed
- ci: adds windows runner to job matrix.
- ci: broadens branch trigger pattern.
- test: normalise file paths to use the current OS's path separator.

### Fixed
- fix: add conditional for building Windows plugin executables.
- fix: correctly determine plugin name and path on windows.
- fix: normalise auto base path separators to URL format.
- fix: use urlpath for joining basePath in resource paths.

## [1.3.0] - 2025-07-07
### Added
- feat: search versioned subdirectory for plugins.

## [1.2.4] - 2025-07-01
### Changed
- refactor: plugin responses can set response file base directory.

### Fixed
- fix: support mixed parameters in path matcher.

## [1.2.3] - 2025-06-29
### Changed
- build: use consistent binary naming inside plugin archives.

## [1.2.2] - 2025-06-29
### Changed
- build: switch platform to use underscores.

## [1.2.1] - 2025-06-29
### Changed
- build: align architecture to imposter-cli and plugins.
- build: compress plugin release assets.

## [1.2.0] - 2025-06-28
### Added
- feat: external plugins (#20)

### Changed
- build: add production build target.
- chore: ignore tool config.
- docs: document rate limiting configuration and usage.
- docs: link to rate limiting.

## [1.1.0] - 2025-06-19
### Added
- feat: add concurrency limit support with custom rate limiting responses. (#19)

## [1.0.0] - 2025-06-19
### Changed
- build(deps): bump golang.org/x/net from 0.36.0 to 0.38.0
- chore(deps): update direct dependencies to latest.
- docs: list failure and delay simulation.
- docs: moves more documentation into docs dir.

### Other
- docs!: stable release.

## [0.30.0] - 2025-06-17
### Added
- feat: adds more log levels to script console.
- feat: make random generator functions available to scripts.

### Changed
- refactor: moves step logic into subpackages.

## [0.29.0] - 2025-06-16
### Added
- feat: add TTL support for in-memory store with automatic key expiration.

### Changed
- docs: document environment variables.
- refactor: align environment variable names for DynamoDB store with other stores.
- refactor: use in-memory store for request store.

## [0.28.1] - 2025-06-13
### Changed
- refactor: remove default expiration in Redis store.

## [0.28.0] - 2025-05-07
### Added
- feat: matched resources and interceptors can log a (templated) string.

### Changed
- test: use exchange object to minimise request args.

### Fixed
- fix: exit with nonzero status if no config files are found.

## [0.27.2] - 2025-04-18
### Changed
- refactor: introduce BaseResource to unify resource structure.

## [0.27.1] - 2025-04-15
### Changed
- chore(deps): bumps github.com/outofcoffee/go-xml-example-generator to v0.4.2.

## [0.27.0] - 2025-04-10
### Added
- feat(openapi): implement spec file resolution and remote retrieval.

## [0.26.0] - 2025-04-10
### Added
- feat: allows validation failure behaviour to be configured.
- feat: support request validation for OpenAPI specs.

### Changed
- docs: adds validation example project.

## [0.25.2] - 2025-04-09
### Changed
- build(deps): bump golang.org/x/net from 0.33.0 to 0.36.0 (#14)

## [0.25.1] - 2025-03-04
### Fixed
- fix: build system.server.url placeholder from server port.

## [0.25.0] - 2025-03-04
### Added
- feat: add CORS handling support.
- feat: support converting legacy colon-style paths to OpenAPI format.

## [0.24.2] - 2025-03-03
### Fixed
- fix: JSONPath should return nil for nonexistent key.

## [0.24.1] - 2025-02-26
### Fixed
- fix: aligns store API responses to original implementation.

## [0.24.0] - 2025-02-25
### Added
- feat: supports withFile, withDelay, withDelayRange and withFailure in scripts.

## [0.23.2] - 2025-02-22
### Fixed
- fix: legacy root resource shouldn't change resource index.
- fix: resolve openapi spec files relative to config file.

## [0.23.1] - 2025-02-18
### Changed
- refactor: improve efficiency of legacy config transformation.
- refactor: simplify legacy config detection.

### Fixed
- fix: legacy config converter should preserve more properties.

## [0.23.0] - 2025-02-18
### Added
- feat: support legacy withData script function.

### Changed
- refactor: use go style for store handler logging.
- refactor: use logger package in store handler.
- test: adds conformance script.

### Fixed
- fix: legacy config converter should preserve response properties.
- fix: support legacy staticData response property.

## [0.22.1] - 2025-02-14
### Changed
- refactor: removes unneeded creation of in-memory store provider.

## [0.22.0] - 2025-02-14
### Added
- feat: include form params in script request context.
- feat: include path params in script request context.

### Changed
- docs: all step types are supported.
- refactor: moves request store handling into store package.
- refactor: supports 'js' as script step lang.

### Fixed
- fix: path params extraction should use request matcher.

## [0.21.1] - 2025-02-10
### Fixed
- fix: legacy config detector should check for scriptFile.

## [0.21.0] - 2025-02-10
### Added
- feat: script steps mutate response state.
- feat: transforms legacy scriptFile config to steps.

## [0.20.0] - 2025-02-09
### Added
- feat: adds remote step support.
- feat: adds script step support.
- feat: adds steps execution skeleton.
- feat: adds steps model and example.

### Changed
- docs: steps and JS scripts are supported.
- refactor: adds exchange to wrap request context.
- refactor: format model.

## [0.19.1] - 2025-02-07
### Changed
- ci: excludes release commit messages from release notes.
- refactor: moves capture config out of request matcher.
- refactor: moves some packages out of internal.

## [0.19.0] - 2025-02-04
### Added
- feat: switches request matcher regex engine to github.com/dlclark/regexp2.

## [0.18.1] - 2025-02-04
### Changed
- docs: setting example name is supported.

### Fixed
- fix: discount negative matches and prefer non-runtime-generated resources.

## [0.18.0] - 2025-02-03
### Added
- feat(openapi): supports setting response example by name.

### Changed
- refactor(soap): preserve response status, delay and failure if fault set.

## [0.17.5] - 2025-01-31
### Changed
- refactor: response file/content handling shouldn't update config.

## [0.17.4] - 2025-01-31
### Changed
- docs: expand testing instructions.
- refactor: handler passes standard response processor to plugin.

## [0.17.3] - 2025-01-30
### Changed
- refactor(openapi): moves response lookup into operation.

## [0.17.2] - 2025-01-30
### Changed
- refactor(openapi): makes response example generation lazy.
- refactor(soap): makes response example generation lazy.
- refactor: adds response trace logging.

## [0.17.1] - 2025-01-30
### Changed
- refactor(soap): improves logging when failing to parse request.

## [0.17.0] - 2025-01-30
### Added
- feat(openapi): return example headers from spec.

### Changed
- test: improves coverage of openapi utils.

### Fixed
- fix(openapi): improves example coercion.

## [0.16.1] - 2025-01-30
### Changed
- docs: composite and XSD type WSDL messages are supported.
- docs: updates CLI link.

### Fixed
- fix: always prepend security interceptors.

## [0.16.0] - 2025-01-29
### Added
- feat(soap): generate synthetic schema for non-element messages.

### Changed
- test: improves coverage of utils.
- test: moves xpath assertions into table.

### Fixed
- fix(soap): improves namespace prefixing for synthetic schemas.
- fix(soap): synthetic schemas should import dependencies.

## [0.15.4] - 2025-01-23
### Changed
- build: creates placeholder directories in Docker image.

### Fixed
- fix: ignore invalid message parts attribute.

## [0.15.3] - 2025-01-23
### Changed
- build: disables cgo in Docker build.

## [0.15.2] - 2025-01-23
### Changed
- refactor: startup log should print version.

## [0.15.1] - 2025-01-23
### Changed
- docs: adds CLI instructions.
- docs: describes recommended approach.
- docs: fully qualify releases URL.
- docs: improves usage instructions.
- docs: indicate version is required when using the CLI.
- docs: provides example for version argument.
- test: moves model tests to separate file.

### Fixed
- fix: resolve preloaded store file paths relative to config file.

## [0.15.0] - 2025-01-22
### Added
- feat(soap): adds message part filtering.
- feat(soap): adds support for message part parsing.

### Changed
- test(soap): merges SOAP 1.1 and 1.2 fault tests.
- test(soap): run against all 3 supported WSDL/SOAP version combinations.

## [0.14.1] - 2025-01-20
### Changed
- docs: adds more metrics to performance results.
- docs: adds performance test results.
- docs: dir responses are supported.
- refactor: normalises file path before building response.
- refactor: normalises response file path and store preload file path.

## [0.14.0] - 2025-01-20
### Added
- feat: supports directory response and wildcard paths.

### Changed
- docs: links to pending issues.
- docs: updates supported features and adds usage.

## [0.13.1] - 2025-01-19
### Changed
- docs: removes duplicate changelog entry.
- refactor(openapi): improves JSON schema example rendering.
- refactor(openapi): improves object example rendering.

## [0.13.0] - 2025-01-18
### Added
- feat(openapi): gather more media types from swagger examples.
- feat(openapi): implements schema example generator.
- feat(openapi): supports OAS3 server paths and swagger basepath.
- feat: adds schema support for anyOf, oneOf and allOf.
- feat: support multiple config dirs.

### Changed
- docs: removes old schema.
- docs: removes some completed items.
- refactor(openapi): be defensive around schemas/components in specs.
- refactor(soap): improves WSDL parser logging.
- refactor: improves example YAML node marshalling.
- refactor: infer schema type from properties if unset.
- refactor: remove unused script.
- test: improves coverage of OAS2 handler.
- test: improves coverage of OAS3 handler.

## [0.12.1] - 2025-01-17
### Fixed
- fix: Resolve preload file paths relative to config file.

## [0.12.0] - 2025-01-17
### Added
- feat(openapi): adds OAS parser.
- feat(openapi): augment config from OpenAPI spec.
- feat(openapi): prepopulates responses for status codes and matching media types.
- feat(openapi): supports OAS2 and OAS3.
- feat: adds boilerplate for openapi plugin.
- feat: skeleton for OpenAPI parser.

### Changed
- refactor(soap): improves augmentation logging.

## [0.11.1] - 2025-01-16
### Changed
- build: adds fmt target.
- build: don't run tests in verbose mode by default.
- refactor: moves matcher unmarshaller to model.

### Fixed
- fix: HTTP method comparison should fold case.

## [0.11.0] - 2025-01-16
### Added
- feat: supports JSONPath and XPath template queries.

## [0.10.1] - 2025-01-15
### Changed
- refactor(soap): removes unneeded matcher types.

### Fixed
- fix(soap): correct single body matcher unmarshalling.
- fix(soap): removes duplicate file and path prefixing.

## [0.10.0] - 2025-01-15
### Added
- feat(soap): adds support for fault generation.

### Changed
- refactor(soap): removes redundant op lookup.

## [0.9.2] - 2025-01-14
### Changed
- refactor(soap): improves 404 resource list.

### Fixed
- fix(soap): fail if a non-matching SOAPAction is specified in the request.

## [0.9.1] - 2025-01-14
### Fixed
- fix: input element namespace should use schema targetNamespace.

## [0.9.0] - 2025-01-14
### Added
- feat: adds XSD base types to schema type system.

## [0.8.1] - 2025-01-13
### Fixed
- fix: processed schemas should inherit ancestor namespace prefixes.

## [0.8.0] - 2025-01-12
### Added
- feat(soap): improves WSDL message parsing.
- feat: adds XML example generator.
- feat: improves SOAP response example generation.

### Changed
- refactor(soap): moves WSDL parser logic into separate files.

### Fixed
- fix: WSDL 2 parser should look up interface operation from binding ref.

## [0.7.0] - 2025-01-08
### Added
- feat(wsdl): prepopulate responses based on WSDL.
- feat: logs start up time.
- feat: supports more legacy format fields.

### Changed
- docs: splits legacy and current schema files.
- refactor: generalises capture signature to support interceptors.
- refactor: improves failed handler logging.
- refactor: lambda init should be conditional on runtime.
- refactor: moves configuration parsing earlier in lifecycle.

### Fixed
- fix(soap): check all attributes of root element to determine WSDL version.

## [0.6.1] - 2025-01-06
### Changed
- build: removes unsupported install flag.

### Fixed
- fix: request header property should be 'requestHeaders'.

## [0.6.0] - 2025-01-06
### Added
- feat: adds anyOf expression matcher.

### Changed
- docs: adds example for security config.
- refactor: improves expression matcher config naming.
- refactor: switches transformed security interceptors to anyOf expressions.

### Fixed
- fix: improves SOAP version namespace validation.

## [0.5.0] - 2025-01-05
### Added
- feat: transforms security blocks into interceptors.

### Changed
- build: adds since config.
- test: adds delay tolerance to more unit test conditions.

## [0.4.1] - 2025-01-05
### Changed
- test: adds delay tolerance to unit test.

## [0.4.0] - 2025-01-05
### Added
- feat: adds 'evals' matcher.

### Changed
- test: improves coverage for legacy config.
- test: splits matcher tests.

## [0.3.0] - 2025-01-04
### Added
- feat: adds config file schema and validator.
- feat: adds support for legacy config format.

## [0.2.0] - 2025-01-03
### Added
- feat: supports system XML namespaces.

### Changed
- docs: fixes JSONPath and XPath example configs.
- docs: improves release template.

## [0.1.2] - 2025-01-03
### Changed
- build: aligns binary name and build tags.
- docs: fixes example path.
- docs: improves installation instructions.

## [0.1.1] - 2025-01-03
### Changed
- ci: goreleaser should set internal version.

## [0.1.0] - 2025-01-03
### Added
- feat: first release.
