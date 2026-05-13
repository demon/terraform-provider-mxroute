package client

type Domain struct {
	Name        string `json:"domain"`
	MailHosting bool   `json:"mail_hosting"`
	SSLEnabled  bool   `json:"ssl_enabled"`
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
