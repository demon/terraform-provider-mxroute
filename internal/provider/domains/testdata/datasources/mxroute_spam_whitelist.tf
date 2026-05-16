variable "domain" {
  type = string
}

data "mxroute_spam_whitelist" "test" {
  domain = var.domain
}
