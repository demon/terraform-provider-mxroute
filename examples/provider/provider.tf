terraform {
  required_providers {
    mxroute = {
      source  = "registry.terraform.io/demon/mxroute"
      version = "~> 0.1"
    }
  }
}

provider "mxroute" {
  server   = "eagle.mxlogin.com"
  username = "myusername"
  apikey   = "your-api-key-here"
}
