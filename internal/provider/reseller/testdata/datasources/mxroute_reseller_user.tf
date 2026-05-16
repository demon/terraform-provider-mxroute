variable "package_name" {
  type = string
}

variable "username" {
  type = string
}

resource "mxroute_reseller_package" "seed" {
  name           = var.package_name
  quota          = "1"
  email_accounts = "10"
}

resource "mxroute_reseller_user" "seed" {
  username = var.username
  email    = "${var.username}@example.com"
  password = "InitialP4ss!"
  package  = mxroute_reseller_package.seed.name
}

data "mxroute_reseller_user" "test" {
  username = mxroute_reseller_user.seed.username
}
