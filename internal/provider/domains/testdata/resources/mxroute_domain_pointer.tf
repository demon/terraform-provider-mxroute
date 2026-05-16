variable "domain" {
  type = string
}

variable "pointer" {
  type = string
}

resource "mxroute_domain_pointer" "test" {
  domain  = var.domain
  pointer = var.pointer
  alias   = true
}
