data "mxroute_dns" "example" {
  domain = "example.com"
}

output "mx_records" {
  value = data.mxroute_dns.example.mx_records
}

output "spf" {
  value = data.mxroute_dns.example.spf
}

output "dkim" {
  value = data.mxroute_dns.example.dkim
}
