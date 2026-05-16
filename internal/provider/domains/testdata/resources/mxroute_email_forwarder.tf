variable "domain" {
  type = string
}

variable "alias" {
  type = string
}

resource "mxroute_email_forwarder" "test" {
  domain       = var.domain
  alias        = var.alias
  destinations = ["forward-target@example.org"]
}
