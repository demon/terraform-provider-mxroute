package provider

import (
	"github.com/demon/terraform-provider-mxroute/internal/acctest"
)

var protoV6ProviderFactories = acctest.ProtoV6ProviderFactories(New("test")())
