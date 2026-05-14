## 0.1.0 (Unreleased)

Initial release.

FEATURES:

* **New Resource:** `mxroute_catch_all` — manages the catch-all behaviour (`fail`, `blackhole`, or forwarding `address`) for unknown recipients on a domain.
* **New Resource:** `mxroute_domain` — manages a domain on the account.
* **New Resource:** `mxroute_domain_pointer` — manages alias/redirect pointers for a domain.
* **New Resource:** `mxroute_email_account` — manages an email mailbox under a domain.
* **New Resource:** `mxroute_email_forwarder` — manages an email forwarder (alias → destinations) under a domain.
* **New Resource:** `mxroute_mail_hosting` — toggles mail hosting for a domain via `PATCH /domains/{domain}/mail-status`.
* **New Data Source:** `mxroute_dns` — returns the recommended DNS records (MX, SPF, DKIM, verification) for a domain.
* **New Data Source:** `mxroute_domain` — reads a single domain, including `mail_hosting`, `ssl_enabled`, and `pointers`.
* **New Data Source:** `mxroute_domains` — lists every domain on the account.
* **New Data Source:** `mxroute_domain_pointers` — lists pointers configured for a domain.
* **New Data Source:** `mxroute_email_accounts` — lists email accounts under a domain.
* **New Data Source:** `mxroute_email_forwarders` — lists email forwarders under a domain.
* **New Data Source:** `mxroute_verification_key` — returns the account-level verification key and its DNS record.
