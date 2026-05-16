variable "domain" {
  type = string
}

resource "mxroute_catch_all" "test" {
  domain = var.domain
  type   = "blackhole"
}
