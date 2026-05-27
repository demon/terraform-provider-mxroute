# Contributing

PRs welcome. Here's what you need to know.

## Setup

You need Go (version pinned in [`go.mod`](go.mod)) and [`golangci-lint`](https://golangci-lint.run/). Everything else comes through `go.mod`.

## Testing

```sh
make test          # unit tests, ~20s, no network
make lint
make generate      # regenerate docs/ from schema + examples
```

`make test` covers the client via `httptest.Server` and the framework wiring for each resource. Use it as your fast feedback loop.

Acceptance tests hit the real API and create real domains and mailboxes. **Use a dedicated test account, not your production one.**

```sh
export MXROUTE_SERVER=eagle.mxlogin.com
export MXROUTE_USERNAME=tfacctest
export MXROUTE_APIKEY=...
export MXROUTE_TEST_DOMAIN=mxroute-tf-acc.example.com
make testacc                                                # ~30 min
go test -run TestAccEmailAccount ./internal/provider/domains  # one test
```

Reseller tests live in their own job and need a reseller-enabled account — see `.github/workflows/test.yml`.

## Before you open the PR

```sh
make lint
make test
make generate && git diff --exit-code docs/
TF_ACC=1 go test -run TestAcc<NewThing> ./internal/provider/... -timeout 20m
```

If any of those fail locally, CI will fail too.

Bump `CHANGELOG.md` under the unreleased section. Keep commit messages short and imperative (look at `git log` for the vibe).

## Adding a resource

The codebase has a shape — copy it.

1. Read the relevant chunk of `api/spec.json` first. If the API behaviour is ambiguous, file an issue before writing code.
2. Add the client method in [`internal/client/`](internal/client/), with a typed response struct in `types.go`. Never return `map[string]any`.
3. Unit-test the client method with `httptest.NewServer` — happy path plus at least one error path.
4. Wire the resource in `internal/provider/<group>/<name>_resource.go`. Use [`internal/providerutil`](internal/providerutil/) for the `Configure` plumbing and the shared validators.
5. CRUD + `ImportState`. Read-after-write to populate computed fields. On 404 from Read, `resp.State.RemoveResource(ctx)`. Tolerate 404 on Delete.
6. Drop a `Validators:` on anything with a documented constraint. Plan-time errors beat apply-time 422s.
7. Example under `examples/resources/<name>/` (`resource.tf` and `import.sh`). `tfplugindocs` inlines it.
8. Acceptance test under `<name>_resource_test.go`. Use `acctest.RandomWithPrefix("tf-acc-")` for collidable names.
9. `make generate`. CI fails on any `docs/` diff.

A bug fix usually only needs steps 3 or 8 plus the CHANGELOG entry.

## Reviewers will check

- Plugin Framework only (lint enforces it).
- HTTP only through `internal/client/`.
- `terraform apply` twice in a row produces no diff and no API write on the second run.
- `Sensitive: true` on anything that could be a secret.
- Server-side drift refreshes into state instead of getting silently clobbered.

## Releasing (maintainers)

Tag-driven, SemVer. Move the unreleased CHANGELOG section under a `## vX.Y.Z` heading, tag on `main`, push. GoReleaser does the rest.
