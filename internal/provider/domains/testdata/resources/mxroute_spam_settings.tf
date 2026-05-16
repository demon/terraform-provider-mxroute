variable "domain" {
  type = string
}

variable "high_score" {
  type = number
}

resource "mxroute_spam_settings" "test" {
  domain     = var.domain
  high_score = var.high_score
}
