variable "domain" {
  type = string
}

data "mxroute_dns" "test" {
  domain = var.domain
}
