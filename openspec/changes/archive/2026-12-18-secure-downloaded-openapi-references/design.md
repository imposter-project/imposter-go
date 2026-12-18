# Design

## Context

`resolveSpecFile` downloads URL-backed specifications to temporary files, after which `newOpenAPIParser` receives only a local path. The parser currently enables the host filesystem whenever the file-reference flag is effective, so it cannot apply a different default to downloaded specifications. See `proposal.md` for the security impact and the spec delta for the required behaviour.

## Goals / Non-Goals

**Goals:**

- Preserve which specifications were downloaded so their file-reference policy can differ from local specifications.
- Require an explicit environment-variable opt-in before a downloaded specification can read local files.
- Restrict opted-in downloads to relative references under the configuration directory, including symbolic-link target validation.
- Load referenced files on demand rather than indexing unrelated files in the configuration directory.

**Non-Goals:**

- Change file-reference behaviour for specifications loaded from local paths.
- Change remote-reference opt-in behaviour or confine local specifications to a new root.
- Add a new configuration format or dependency.

## Decisions

1. **Carry source metadata in `parserOptions`.** `NewPluginHandler` records whether the original `specFile` is an HTTP or HTTPS URL and passes the configuration directory as the approved file-reference root. This avoids inferring trust from the temporary download path.
2. **Distinguish an explicit opt-in from the flag default.** Local specifications continue to use `feature.Bool(flagAllowFileRefs)`. Downloaded specifications require the environment variable to be present and equal to `true` case-insensitively after trimming whitespace; an unset, false or unrecognised value disables file references for that download.
3. **Use a confined, on-demand local filesystem for opted-in downloads.** The filesystem implements libopenapi's local filesystem contract with an empty preloaded-file set. It canonicalises the approved root, rejects absolute names and lexical escapes, resolves symbolic links and checks the resolved target remains under the root before reading it. `BasePath` alone is not treated as a security boundary.
4. **Validate `$ref` values before path normalisation.** The downloaded root document and each referenced local document are scanned as YAML (which also covers JSON). Absolute local references and references whose canonical targets escape the approved root are rejected. Internal fragment-only and HTTP(S) references are left to the existing remote/local resolution rules. This complements the filesystem check because libopenapi can convert an absolute reference to a relative path before calling the filesystem.
5. **Return validated file contents from the confined filesystem.** Files are read once after validation and returned from memory, so the bytes checked for nested references are the bytes supplied to libopenapi. A `Stat` implementation avoids reading file contents during path-existence checks.

## Risks / Trade-offs

- [Explicit opt-in still permits reading files inside the configuration directory] → Document the approved root in the spec and test that absolute, traversing and symbolic-link escapes are rejected.
- [Libopenapi normalises some paths before filesystem calls] → Validate raw `$ref` values as well as enforcing canonical containment in the filesystem.
- [Temporary download files remain outside the approved root] → Read the root document from the existing download path but resolve every external local reference against the configuration directory.
- [Existing URL-backed configurations may rely on implicit local references] → Require the explicit opt-in and relative files under the configuration directory; the previous version remains the rollback path.

## Migration Plan

Users with URL-backed specifications that legitimately use local references must set `IMPOSTER_OPENAPI_ALLOW_FILE_REFS=true` and move or reference those files by relative paths within the configuration directory. No migration is needed for local specifications or downloads without local file references. Rolling back the binary restores the previous behaviour.
