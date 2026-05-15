data "mxroute_reseller_packages" "all" {}

output "package_names" {
  value = data.mxroute_reseller_packages.all.packages
}
