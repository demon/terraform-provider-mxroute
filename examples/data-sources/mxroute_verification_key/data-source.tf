data "mxroute_verification_key" "example" {}

output "verification_key" {
  value = data.mxroute_verification_key.example.key
}

output "verification_record" {
  value = data.mxroute_verification_key.example.record
}
