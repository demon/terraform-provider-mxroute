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

// PreCheckReseller loads reseller-scoped MXRoute credentials and skips the
// test if any are missing. Reseller acceptance tests run against a separate
// account from the standard ones, so they read MXROUTE_RESELLER_* env vars.
func PreCheckReseller(t *testing.T) Env {
	t.Helper()
	env := Env{
		Server:   os.Getenv("MXROUTE_RESELLER_SERVER"),
		Username: os.Getenv("MXROUTE_RESELLER_USERNAME"),
		APIKey:   os.Getenv("MXROUTE_RESELLER_APIKEY"),
	}
	if env.Server == "" {
		t.Skip("MXROUTE_RESELLER_SERVER must be set")
	}
	if env.Username == "" {
		t.Skip("MXROUTE_RESELLER_USERNAME must be set")
	}
	if env.APIKey == "" {
		t.Skip("MXROUTE_RESELLER_APIKEY must be set")
	}
	return env
}

func ProtoV6ProviderFactories(p provider.Provider) map[string]func() (tfprotov6.ProviderServer, error) {
	return map[string]func() (tfprotov6.ProviderServer, error){
		"mxroute": providerserver.NewProtocol6WithError(p),
	}
}
