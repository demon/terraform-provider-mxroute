# terraform-provider-mxroute

[![Tests](https://github.com/demon/terraform-provider-mxroute/actions/workflows/test.yml/badge.svg)](https://github.com/demon/terraform-provider-mxroute/actions/workflows/test.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/demon/terraform-provider-mxroute.svg)](https://pkg.go.dev/github.com/demon/terraform-provider-mxroute)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Terraform provider for [MXroute](https://mxroute.com) email hosting, built on the [MXroute REST API](https://api.mxroute.com/docs). Manages domains, mailboxes, forwarders, catch-all behaviour, spam filtering, and (where the account is reseller-enabled) reseller packages and users.

Published on the [Terraform Registry](https://registry.terraform.io/providers/demon/mxroute/latest) and the [OpenTofu Registry](https://search.opentofu.org/provider/demon/mxroute/latest) as `demon/mxroute`.

## Install

```terraform
terraform {
  required_providers {
    mxroute = {
      source  = "demon/mxroute"
      version = "~> 0.4"
    }
  }
}
```

## Authenticate

Generate an API key at [`panel.mxroute.com/api-keys.php`](https://panel.mxroute.com/api-keys.php) and configure the provider with three values, either as arguments or via environment variables (`MXROUTE_SERVER`, `MXROUTE_USERNAME`, `MXROUTE_APIKEY`).

```terraform
provider "mxroute" {
  server   = "eagle.mxlogin.com"
  username = "myusername"
  apikey   = "..." # prefer MXROUTE_APIKEY
}

resource "mxroute_domain" "example" {
  name = "example.com"
}

resource "mxroute_mail_hosting" "example" {
  domain  = mxroute_domain.example.name
  enabled = true
}
```

Full schema and per-resource examples live under [`docs/`](docs/) (also browsable on the Registry).

## Develop

Requires the Go version pinned in [`go.mod`](go.mod).

```sh
make build         # go build
make test          # unit tests
make lint          # golangci-lint
make generate      # regenerate docs from schema + examples
```

Acceptance tests hit the live API and need `TF_ACC=1` plus a dedicated test account:

```sh
export MXROUTE_SERVER=eagle.mxlogin.com
export MXROUTE_USERNAME=myusername
export MXROUTE_APIKEY=...
export MXROUTE_TEST_DOMAIN=test.example.com
make testacc
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for the full workflow, including how to add a new resource. Security issues: see [SECURITY.md](SECURITY.md).

## License

[MIT](LICENSE)
