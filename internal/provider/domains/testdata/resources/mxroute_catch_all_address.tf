variable "domain" {
  type = string
}

variable "address" {
  type = string
}

resource "mxroute_catch_all" "test" {
  domain  = var.domain
  type    = "address"
  address = var.address
}
