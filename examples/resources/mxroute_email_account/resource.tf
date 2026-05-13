resource "mxroute_domain" "primary" {
  name = "example.com"
}

resource "mxroute_email_account" "info" {
  domain   = mxroute_domain.primary.name
  username = "info"
  password = "Ch4ngeMe!"
  quota    = 2048
  limit    = 1000
}
