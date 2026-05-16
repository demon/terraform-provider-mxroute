package client

// CreateDomainResponse is the response body of POST /domains.
type CreateDomainResponse struct {
	SSLEnabled bool `json:"ssl_enabled"`
}

// GetDomainResponse is the response body of GET /domains/{domain}.
type GetDomainResponse struct {
	Name        string `json:"domain"`
	MailHosting bool   `json:"mail_hosting"`
	SSLEnabled  bool   `json:"ssl_enabled"`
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

type ResellerUser struct {
	Username  string            `json:"username"`
	Email     string            `json:"email"`
	Domain    string            `json:"domain"`
	Package   string            `json:"package"`
	Suspended bool              `json:"suspended"`
	Quota     ResellerUserQuota `json:"quota"`
}

type ResellerUserQuota struct {
	Limit     *int64  `json:"limit"`
	Used      float64 `json:"used"`
	Unlimited bool    `json:"unlimited"`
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

type SpamSettings struct {
	HighScore int64 `json:"high_score"`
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

type Quota struct {
	Username    string         `json:"username"`
	TotalUsed   int64          `json:"total_used"`
	TotalLimit  int64          `json:"total_limit"`
	PercentUsed float64        `json:"percent_used"`
	Breakdown   QuotaBreakdown `json:"breakdown"`
	GracePeriod *GracePeriod   `json:"grace_period"`
	UpdatedAt   string         `json:"updated_at"`
}

type QuotaBreakdown struct {
	Email     int64 `json:"email"`
	Web       int64 `json:"web"`
	Databases int64 `json:"databases"`
	Backups   int64 `json:"backups"`
	Other     int64 `json:"other"`
}

type GracePeriod struct {
	DaysRemaining int64  `json:"days_remaining"`
	Deadline      string `json:"deadline"`
}

type EmailQuota struct {
	Username string              `json:"username"`
	Accounts []EmailQuotaAccount `json:"accounts"`
}

type EmailQuotaAccount struct {
	EmailAddress string `json:"email_address"`
	SizeBytes    int64  `json:"size_bytes"`
	UpdatedAt    string `json:"updated_at"`
}
