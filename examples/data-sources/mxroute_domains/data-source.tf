data "mxroute_domains" "all" {}

output "domain_names" {
  value = data.mxroute_domains.all.domains
}
