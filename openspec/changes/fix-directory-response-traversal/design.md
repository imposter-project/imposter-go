# Design

## Context

`processResponse` joins the configured response directory and the wildcard-derived request path, then calls `utils.ValidatePath` with the configuration directory. The request URL path is decoded before this processing, so encoded dot segments become parent path elements. See `proposal.md` for the impact and the specification delta for the required behaviour.

## Goals / Non-Goals

**Goals:**

- Validate the wildcard-derived path against the configured response directory.
- Retain the existing configuration-directory validation before every response file read.
- Reuse the existing status 500 and `Invalid file path` response for rejected paths.

**Non-Goals:**

- Change ordinary response-file path policy or configuration formats.
- Resolve symbolic links or change behaviour outside directory response path validation.

## Decisions

1. **Use relative-path containment in `utils.ValidatePath`.** Clean the base and candidate paths, then use `filepath.Rel` to compare them. Reject a relative result that is `..`, begins with `..` followed by a path separator, or is absolute; also reject an error from `filepath.Rel`. This supports a nested response directory as the base instead of relying on a string prefix.
2. **Apply two checks to directory responses.** Validate `requestSpecificPath` against `filepath.Join(fileBaseDir, resp.Dir)` in the directory-response branch. Continue to validate the joined `respFile` against `fileBaseDir` in the common file-reading branch. The first check confines the request-derived portion to `resp.Dir`; the second prevents the configured directory itself from escaping the configuration root.
3. **Add focused regression coverage.** Add a response-processor test with a sibling `imposter-config.yaml` containing a marker and an encoded parent segment in the request path. Assert status 500 and that the marker is absent. Extend path utility tests for valid and escaping paths relative to a nested base directory, and retain the existing valid directory and ordinary file cases.

## Risks / Trade-offs

- [Cleaning can hide traversal that leaves and re-enters the base] → Compare the cleaned candidate with `filepath.Rel`; only paths whose cleaned result remains within the base are accepted.
- [The additional check could reject valid nested files] → Retain and run tests for nested files, index files and ordinary response files.

## Migration Plan

No configuration or data migration is required. Roll back by reverting the change; existing valid response paths retain their previous behaviour.
