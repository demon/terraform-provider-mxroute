variable "domain" {
  type = string
}

variable "username" {
  type = string
}

variable "password" {
  type      = string
  sensitive = true
}

variable "quota" {
  type = number
}

variable "limit" {
  type = number
}

resource "mxroute_email_account" "test" {
  domain   = var.domain
  username = var.username
  password = var.password
  quota    = var.quota
  limit    = var.limit
}
