data "mxroute_reseller_users" "all" {}

output "package_names" {
  value = data.mxroute_reseller_users.all.users
}
