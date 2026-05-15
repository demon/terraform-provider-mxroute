resource "mxroute_domain" "example" {
  name = "example.com"
}

resource "mxroute_spam_settings" "example" {
  domain     = mxroute_domain.example.name
  high_score = 8
}
