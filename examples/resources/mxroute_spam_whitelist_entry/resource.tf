resource "mxroute_domain" "example" {
  name = "example.com"
}

resource "mxroute_spam_whitelist_entry" "trusted" {
  domain = mxroute_domain.example.name
  entry  = "*@trusted.com"
}
