package client

type Domain struct {
	Name        string   `json:"domain"`
	MailHosting bool     `json:"mail_hosting"`
	SSLEnabled  bool     `json:"ssl_enabled"`
	Pointers    []string `json:"pointers"`
}

type CatchAll struct {
	Type        string `json:"type"`
	Address     string `json:"address"`
	Description string `json:"description"`
}

type DomainPointer struct {
	Pointer string `json:"pointer"`
	Type    string `json:"type"`
	Target  string `json:"target"`
}

type EmailAccount struct {
	Username  string  `json:"username"`
	Email     string  `json:"email"`
	Quota     int64   `json:"quota"`
	Usage     float64 `json:"usage"`
	Limit     int64   `json:"limit"`
	Sent      int64   `json:"sent"`
	Suspended bool    `json:"suspended"`
}

type Forwarder struct {
	Alias        string   `json:"alias"`
	Email        string   `json:"email"`
	Destinations []string `json:"destinations"`
}

type DNSRecord struct {
	Type        string `json:"type"`
	Name        string `json:"name"`
	Value       string `json:"value"`
	Description string `json:"description,omitempty"`
}

type DNSMXRecord struct {
	Priority    int    `json:"priority"`
	Hostname    string `json:"hostname"`
	Description string `json:"description"`
}

type DNSInfo struct {
	MXRecords    []DNSMXRecord `json:"mx_records"`
	SPF          *DNSRecord    `json:"spf"`
	DKIM         *DNSRecord    `json:"dkim"`
	Verification *DNSRecord    `json:"verification"`
}

type ResellerPackage struct {
	Name     string                  `json:"name"`
	Settings ResellerPackageSettings `json:"settings"`
}

type ResellerPackageSettings struct {
	QuotaGB         *float64 `json:"quota_gb"`
	QuotaUnlimited  bool     `json:"quota_unlimited"`
	Domains         *int64   `json:"domains"`
	EmailAccounts   *int64   `json:"email_accounts"`
	EmailForwarders *int64   `json:"email_forwarders"`
	DomainPointers  *int64   `json:"domain_pointers"`
}

type VerificationKey struct {
	Key    string `json:"key"`
	Record struct {
		Type  string `json:"type"`
		Name  string `json:"name"`
		Value string `json:"value"`
	} `json:"record"`
	Description string `json:"description"`
}
