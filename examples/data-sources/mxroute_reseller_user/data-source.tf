data "mxroute_reseller_user" "alice" {
  username = "alice"
}

output "alice_package" {
  value = data.mxroute_reseller_user.alice.package
}
