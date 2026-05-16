variable "domain" {
  type = string
}

variable "enabled" {
  type = bool
}

resource "mxroute_mail_hosting" "test" {
  domain  = var.domain
  enabled = var.enabled
}
