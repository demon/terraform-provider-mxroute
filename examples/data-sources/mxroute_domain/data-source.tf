data "mxroute_domain" "example" {
  name = "example.com"
}

output "mail_hosting_enabled" {
  value = data.mxroute_domain.example.mail_hosting
}

output "pointers" {
  value = data.mxroute_domain.example.pointers
}
