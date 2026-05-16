variable "domain" {
  type = string
}

data "mxroute_spam_blacklist" "test" {
  domain = var.domain
}
