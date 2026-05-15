package reseller

import (
	"strconv"

	"github.com/demon/terraform-provider-mxroute/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// settingsToStrings converts the API's nullable-integer + quota_unlimited
// representation back into the "<n>" / "unlimited" string form that matches
// the POST/PATCH input contract.
func settingsToStrings(s client.ResellerPackageSettings) (quota, domains, emailAccounts, emailForwarders, domainPointers types.String) {
	quota = quotaString(s)
	domains = limitString(s.Domains)
	emailAccounts = limitString(s.EmailAccounts)
	emailForwarders = limitString(s.EmailForwarders)
	domainPointers = limitString(s.DomainPointers)
	return
}

func quotaString(s client.ResellerPackageSettings) types.String {
	if s.QuotaUnlimited {
		return types.StringValue("unlimited")
	}
	if s.QuotaGB == nil {
		return types.StringNull()
	}
	return types.StringValue(strconv.FormatFloat(*s.QuotaGB, 'f', -1, 64))
}

func limitString(v *int64) types.String {
	if v == nil {
		return types.StringValue("unlimited")
	}
	return types.StringValue(strconv.FormatInt(*v, 10))
}
