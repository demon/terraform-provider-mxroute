resource "mxroute_reseller_user" "alice" {
  username = "alice"
  email    = "alice@example.com"
  password = "Sup3rSecret!"
  package  = "starter"
}
