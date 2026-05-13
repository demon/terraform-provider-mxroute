resource "mxroute_domain" "primary" {
  name = "example.com"
}

resource "mxroute_email_forwarder" "sales" {
  domain       = mxroute_domain.primary.name
  alias        = "sales"
  destinations = ["team@otherdomain.com"]
}
