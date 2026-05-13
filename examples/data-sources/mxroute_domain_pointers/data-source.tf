data "mxroute_domain_pointers" "all" {
  domain = "example.com"
}

output "pointer_names" {
  value = [for p in data.mxroute_domain_pointers.all.pointers : p.pointer]
}
