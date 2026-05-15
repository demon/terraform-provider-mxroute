package reseller_test

import (
	"github.com/demon/terraform-provider-mxroute/internal/acctest"
	"github.com/demon/terraform-provider-mxroute/internal/provider"
)

var protoV6ProviderFactories = acctest.ProtoV6ProviderFactories(provider.New("test")())
