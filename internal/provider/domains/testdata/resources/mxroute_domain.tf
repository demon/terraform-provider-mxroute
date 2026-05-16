variable "name" {
  type = string
}

resource "mxroute_domain" "test" {
  name = var.name
}
