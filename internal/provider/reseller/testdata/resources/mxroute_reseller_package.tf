variable "name" {
  type = string
}

variable "quota" {
  type = string
}

variable "domains" {
  type = string
}

variable "email_accounts" {
  type = string
}

variable "email_forwarders" {
  type = string
}

variable "domain_pointers" {
  type = string
}

resource "mxroute_reseller_package" "test" {
  name             = var.name
  quota            = var.quota
  domains          = var.domains
  email_accounts   = var.email_accounts
  email_forwarders = var.email_forwarders
  domain_pointers  = var.domain_pointers
}
