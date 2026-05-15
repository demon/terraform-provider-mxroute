data "mxroute_quota" "example" {}

output "total_used" {
  value = data.mxroute_quota.example.total_used
}

output "percent_used" {
  value = data.mxroute_quota.example.percent_used
}

output "breakdown" {
  value = data.mxroute_quota.example.breakdown
}
