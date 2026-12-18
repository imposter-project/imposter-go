# Design

## Context

See proposal.md for the security bypass and the delta specs for the required behaviour. `RunPipeline` collects every matching resource and delegates selection to `matcher.FindBestMatch`, the only production caller. Selection currently compares scores before considering `RuntimeGenerated`, so a generated fallback with more satisfied criteria wins and the pipeline evaluates security on that fallback instead of the configured resource.

OpenAPI and SOAP generated interceptors run before resource selection. They capture the matched operation and response and can prepare a generated example for a configured resource that does not declare its own response. Their order is therefore distinct from the fallback resource selection being fixed.

## Goals / Non-Goals

**Goals:**

- Make configured matches a separate, higher-priority group in the existing best-match function.
- Preserve score, wildcard and first-match behaviour within the configured and generated groups.
- Exercise the actual OpenAPI and SOAP handler paths with `/{id}` and `/*` resources using `default: Deny`.

**Non-Goals:**

- Changing generated interceptor ordering, response generation, security evaluation or configuration loading.
- Changing relative ranking between two configured resources or between two generated resources.
- Changing protocol-specific specifications; the shared behaviour belongs to the core matching and security capabilities.

## Decisions

### Prioritise configured matches inside `FindBestMatch`

Compare `RuntimeGenerated` before scores in the existing selection loop. When the statuses differ, retain the configured match; when they match, run the existing score and wildcard comparison. This removes generated matches from contention whenever a configured match exists, independent of slice order and score, without allocating a filtered slice. Remove the obsolete equal-score generated-versus-configured tie branch.

This keeps the policy at the single selection point used by the pipeline, rather than duplicating it in OpenAPI and SOAP.

*Alternative considered:* filter matches in `RunPipeline` or build a filtered slice at the start of `FindBestMatch`. Filtering in the caller would leave the selector implementing a different priority rule, while building a slice adds an allocation on every selection. The comparison loop applies the same priority without either drawback.

### Leave generated interceptors unchanged

Generated interceptors still capture operation details and prepare specification examples. Once a configured resource is selected, its security runs before its own captures, steps and response; the existing rejection path replaces any response prepared by an earlier interceptor. When no configured resource matches, the generated fallback resource is selected as before.

*Alternative considered:* suppress generated interceptors whenever a configured resource matches. This would require matching resources before interceptor processing, would disrupt configured resources that rely on generated examples, and is not needed to enforce the selected resource's security.

## Risks / Trade-offs

- [A broad configured resource now overrides a more specific generated operation] → This is the required security boundary. Tests cover both parameter and wildcard paths, and the updated matching spec records the priority.
- [Generated response state exists before a security rejection] → The existing security rejection clears explicit response flags and writes the complete 401 response. Plugin regression tests assert the status, body, content type and absence of generated content.

## Migration Plan

No configuration migration is required. Deploy the shared selection fix with the OpenAPI and SOAP regression tests; revert the change to restore the previous selection behaviour if necessary.
