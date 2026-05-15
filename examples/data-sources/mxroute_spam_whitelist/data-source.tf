data "mxroute_spam_whitelist" "all" {
  domain = "example.com"
}

output "whitelist_entries" {
  value = data.mxroute_spam_whitelist.all.entries
}
