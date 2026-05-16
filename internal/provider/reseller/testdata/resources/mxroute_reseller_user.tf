variable "package_a" {
  type = string
}

variable "package_b" {
  type = string
}

variable "username" {
  type = string
}

variable "password" {
  type      = string
  sensitive = true
}

variable "active_package" {
  type        = string
  description = "Selects which seeded package to assign to the user. Must be either var.package_a or var.package_b."
}

variable "suspended" {
  type = bool
}

resource "mxroute_reseller_package" "a" {
  name           = var.package_a
  quota          = "1"
  email_accounts = "10"
}

resource "mxroute_reseller_package" "b" {
  name           = var.package_b
  quota          = "2"
  email_accounts = "20"
}

resource "mxroute_reseller_user" "test" {
  username  = var.username
  email     = "${var.username}@example.com"
  password  = var.password
  package   = var.active_package == var.package_b ? mxroute_reseller_package.b.name : mxroute_reseller_package.a.name
  suspended = var.suspended
}
