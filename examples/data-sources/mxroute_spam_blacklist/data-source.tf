data "mxroute_spam_blacklist" "all" {
  domain = "example.com"
}

output "blacklist_entries" {
  value = data.mxroute_spam_blacklist.all.entries
}
