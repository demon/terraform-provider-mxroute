resource "mxroute_reseller_package" "starter" {
  name             = "starter"
  quota            = "5"
  domains          = "3"
  email_accounts   = "50"
  email_forwarders = "100"
  domain_pointers  = "unlimited"
}
