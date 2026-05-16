variable "domain" {
  type = string
}

variable "entry" {
  type = string
}

resource "mxroute_spam_blacklist_entry" "test" {
  domain = var.domain
  entry  = var.entry
}
