package acctest

import (
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

type Env struct {
	Server, Username, APIKey, Domain, NewDomain string
}

func PreCheck(t *testing.T) {
	if v := os.Getenv("MXROUTE_SERVER"); v == "" {
		t.Fatal("MXROUTE_SERVER must be set for acceptance tests")
	}
	if v := os.Getenv("MXROUTE_USERNAME"); v == "" {
		t.Fatal("MXROUTE_USERNAME must be set for acceptance tests")
	}
	if v := os.Getenv("MXROUTE_APIKEY"); v == "" {
		t.Fatal("MXROUTE_APIKEY must be set for acceptance tests")
	}
}

func GetTestDomain(t *testing.T) string {
	testDomain := os.Getenv("MXROUTE_TEST_DOMAIN")
	if testDomain == "" {
		t.Skip("MXROUTE_TEST_DOMAIN must be set for this test.")
	}
	return testDomain
}

func GetNewTestDomain(t *testing.T) string {
	testDomain := os.Getenv("MXROUTE_NEW_TEST_DOMAIN")
	if testDomain == "" {
		t.Skip("MXROUTE_NEW_TEST_DOMAIN must be set for this test.")
	}
	return testDomain
}

func PreCheckReseller(t *testing.T) {
	if v := os.Getenv("MXROUTE_TEST_RESELLER"); v == "" {
		t.Skip("MXROUTE_TEST_RESELLER is unset, skipping test.")
	}
}

func ProtoV6ProviderFactories(p provider.Provider) map[string]func() (tfprotov6.ProviderServer, error) {
	return map[string]func() (tfprotov6.ProviderServer, error){
		"mxroute": providerserver.NewProtocol6WithError(p),
	}
}
