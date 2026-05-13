data "mxroute_email_forwarders" "all" {
  domain = "example.com"
}

output "forwarder_aliases" {
  value = [for f in data.mxroute_email_forwarders.all.forwarders : f.alias]
}
