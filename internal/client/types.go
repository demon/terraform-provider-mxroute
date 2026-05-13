package client

type Domain struct {
	Name        string `json:"domain"`
	MailHosting bool   `json:"mail_hosting"`
	SSLEnabled  bool   `json:"ssl_enabled"`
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

type VerificationKey struct {
	Key    string `json:"key"`
	Record struct {
		Type  string `json:"type"`
		Name  string `json:"name"`
		Value string `json:"value"`
	} `json:"record"`
	Description string `json:"description"`
}
