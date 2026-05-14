resource "mxroute_domain" "example" {
  name = "example.com"
}

resource "mxroute_mail_hosting" "example" {
  domain  = mxroute_domain.example.name
  enabled = true
}
