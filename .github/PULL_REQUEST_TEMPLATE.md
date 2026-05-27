<!--
Thanks for the PR. Filling this out makes review faster.

If this is a security fix, please coordinate via SECURITY.md instead of opening a public PR.
-->

## What and why

<!-- One or two sentences. What changed, and why does it need to change? Link the API endpoint or issue if relevant. -->

## Checklist

- [ ] `make lint` is clean
- [ ] `make test` is clean
- [ ] `make generate` produces no `docs/` diff
- [ ] For new resources or schema-affecting changes, the acceptance test passes against a real MXroute account (`TF_ACC=1 go test -run TestAcc<Name> ./internal/provider/... -timeout 20m`)
- [ ] `CHANGELOG.md` updated under the unreleased section
- [ ] No secrets or PII in committed examples / fixtures

## Notes for reviewers

<!-- Anything reviewers should know but that doesn't belong in the commit message: tradeoffs you considered, things you intentionally skipped, follow-ups you're deferring. -->
