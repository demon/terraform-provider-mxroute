package providerutil

import (
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

// Reusable schema validators that surface MXroute's documented constraints at
// plan time, so users see errors in `terraform plan` instead of an apply-time
// 422 from the API. Patterns are deliberately permissive: the API is still the
// ultimate authority, and over-strict client-side validation creates worse UX
// than a deferred server error.

const (
	LOCAL_PART = `^[A-Za-z0-9._+-]+`
	DOMAIN     = `[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?(?:\.[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?)+$`
)

var (
	// case-insensitive DNS-label-shaped domain.
	domainNameRe = regexp.MustCompile(`(?i)^` + DOMAIN)

	// permissive local-part — what most mail providers accept.
	localPartRe = regexp.MustCompile(LOCAL_PART + `$`)

	// "looks like an email" rather than RFC 5322: one @, something each side.
	emailRe = regexp.MustCompile(`(?i)` + LOCAL_PART + `@` + DOMAIN)

	// Reseller-package numeric setting: an integer or the literal "unlimited".
	numericOrUnlimitedRe = regexp.MustCompile(`^(unlimited|\d+)$`)
)

// DomainName validates a value looks like a DNS domain name.
func DomainName() validator.String {
	return stringvalidator.RegexMatches(domainNameRe, "must be a valid domain name (e.g. `example.com`)")
}

// LocalPart validates the part of an email address before the `@`.
func LocalPart() validator.String {
	return stringvalidator.RegexMatches(localPartRe, "must contain only letters, digits, `.`, `_`, `+`, or `-`")
}

// Email validates a value looks like a full `local@domain` email address.
func Email() validator.String {
	return stringvalidator.RegexMatches(emailRe, "must be a valid email address (e.g. `you@example.com`)")
}

// NumericOrUnlimited validates a reseller-package count: a non-negative
// integer expressed as a string, or the literal `"unlimited"`.
func NumericOrUnlimited() validator.String {
	return stringvalidator.RegexMatches(numericOrUnlimitedRe, "must be a non-negative integer or the literal `unlimited`")
}
