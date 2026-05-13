resource "mxroute_domain" "primary" {
  name = "example.com"
}

resource "mxroute_domain_pointer" "alias" {
  domain  = mxroute_domain.primary.name
  pointer = "example.net"
  alias   = true
}
