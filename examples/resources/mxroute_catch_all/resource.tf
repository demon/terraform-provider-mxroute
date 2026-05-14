resource "mxroute_domain" "example" {
  name = "example.com"
}

resource "mxroute_catch_all" "example" {
  domain  = mxroute_domain.example.name
  type    = "address"
  address = "catchall@example.com"
}
