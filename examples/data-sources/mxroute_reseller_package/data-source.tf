data "mxroute_reseller_package" "basic" {
  name = "basic"
}

output "basic_email_accounts" {
  value = data.mxroute_reseller_package.basic.email_accounts
}
