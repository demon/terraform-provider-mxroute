variable "domain" {
  type = string
}

data "mxroute_email_forwarders" "test" {
  domain = var.domain
}
