## 0.5.0 (Unreleased)

- Test cleanup -- mark spam related resources as skipped, split up Github Actions runs
- README rewrite. Add SECURITY & CONTRIBUTING docs. Add issue & PR templates. Fix MXroute spelling consistently.
- Refactor the HTTP client for clarity and reduce duplication across endpoint methods.
- Harden the HTTP client: set a 60s timeout, hoist retry constants, preserve the API error envelope on retry exhaustion so callers can `errors.As(*client.APIError)`, and stop swallowing JSON decode failures in error responses.
- Add `httptest`-based unit test coverage for the client (auth headers, error decoding, 404 handling, 429/5xx retries, retry exhaustion, context cancellation, body serialization).
- Drop the hand-rolled `containsString` helper in favour of `slices.Contains`.
- Extract the `Configure` boilerplate into a new `internal/providerutil` package.
- Add schema validators for every documented constraint that wasn't being enforced: domain-name format, email format, local-part format, password length, quota/limit ranges, reseller username/package-name patterns, and the `unlimited`-or-numeric reseller setting format. Errors now surface at plan time instead of apply.

## 0.4.1 (Released)

Fixed the test for the `mxroute_catch_all` resource

## 0.4.0 (Released)

No changes in this release, simply using a different GPG key for signing release
