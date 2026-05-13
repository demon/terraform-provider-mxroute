data "mxroute_email_accounts" "all" {
  domain = "example.com"
}

output "mailbox_emails" {
  value = [for a in data.mxroute_email_accounts.all.accounts : a.email]
}
