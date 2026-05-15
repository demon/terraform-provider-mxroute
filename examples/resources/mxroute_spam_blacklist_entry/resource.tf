resource "mxroute_domain" "example" {
  name = "example.com"
}

resource "mxroute_spam_blacklist_entry" "spammer" {
  domain = mxroute_domain.example.name
  entry  = "*@spammer.test"
}
