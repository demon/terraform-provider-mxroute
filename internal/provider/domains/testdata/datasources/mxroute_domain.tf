variable "domain" {
  type = string
}

data "mxroute_domain" "test" {
  name = var.domain
}
