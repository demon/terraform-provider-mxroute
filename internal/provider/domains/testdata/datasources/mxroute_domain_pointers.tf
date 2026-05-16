variable "domain" {
  type = string
}

data "mxroute_domain_pointers" "test" {
  domain = var.domain
}
