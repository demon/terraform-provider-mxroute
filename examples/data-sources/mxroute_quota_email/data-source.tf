data "mxroute_quota_email" "example" {}

output "mailbox_count" {
  value = length(data.mxroute_quota_email.example.accounts)
}

output "largest_mailbox" {
  value = try(data.mxroute_quota_email.example.accounts[0], null)
}
