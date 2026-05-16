variable "name" {
  type = string
}

resource "mxroute_reseller_package" "seed" {
  name           = var.name
  quota          = "2"
  email_accounts = "25"
}

data "mxroute_reseller_package" "test" {
  name = mxroute_reseller_package.seed.name
}
