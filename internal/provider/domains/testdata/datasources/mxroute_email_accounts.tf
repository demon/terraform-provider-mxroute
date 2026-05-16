variable "domain" {
  type = string
}

data "mxroute_email_accounts" "test" {
  domain = var.domain
}
