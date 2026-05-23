package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const (
	baseURL = "https://api.mxroute.com"

	// defaultHTTPTimeout bounds a single API call (including TLS handshake)
	// so a stuck connection can't hang a terraform run indefinitely.
	defaultHTTPTimeout = 60 * time.Second

	maxAttempts   = 5
	maxRetryDelay = 30 * time.Second
)

type Client struct {
	baseURL  string
	server   string
	username string
	apiKey   string
	http     *http.Client
}

func New(server, username, apiKey string) *Client {
	return &Client{
		baseURL:  baseURL,
		server:   server,
		username: username,
		apiKey:   apiKey,
		http:     &http.Client{Timeout: defaultHTTPTimeout},
	}
}

func (c *Client) do(ctx context.Context, method, path string, body any) (*http.Response, error) {
	var buf []byte
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		buf = b
	}

	for attempt := range maxAttempts {
		req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bytes.NewReader(buf))
		if err != nil {
			return nil, err
		}
		req.Header.Set("X-Server", c.server)
		req.Header.Set("X-Username", c.username)
		req.Header.Set("X-API-Key", c.apiKey)
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}

		resp, err := c.http.Do(req)
		if err != nil {
			return nil, err
		}

		if resp.StatusCode != 429 && resp.StatusCode < 500 {
			return resp, nil
		}

		if attempt == maxAttempts-1 {
			// Decode the API error envelope so callers can errors.As(*APIError)
			// instead of getting a bare string after retries exhaust.
			apiErr := decodeAPIError(resp)
			resp.Body.Close()
			return nil, fmt.Errorf("%s %s: giving up after %d attempts: %w", method, path, maxAttempts, apiErr)
		}
		wait := retryWait(attempt, resp.Header.Get("X-RateLimit-Reset"))
		resp.Body.Close()
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(wait):
		}
	}
	return nil, fmt.Errorf("%s %s: exhausted retries", method, path)
}

func (c *Client) doDelete(ctx context.Context, path string) error {
	resp, err := c.do(ctx, "DELETE", path, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 204 || resp.StatusCode == 404 {
		return nil
	}
	return decodeAPIError(resp)
}

func doGetList[T any](ctx context.Context, c *Client, path string) ([]T, error) {
	resp, err := c.do(ctx, "GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 404 {
		return nil, nil
	}
	if resp.StatusCode != 200 {
		return nil, decodeAPIError(resp)
	}
	var out struct {
		Data []T `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return out.Data, nil
}

func (c *Client) doPatch(ctx context.Context, path string, body any) error {
	resp, err := c.do(ctx, "PATCH", path, body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if isOK(resp.StatusCode) {
		return nil
	}
	return decodeAPIError(resp)
}

func (c *Client) doPost(ctx context.Context, path string, body any) error {
	resp, err := c.do(ctx, "POST", path, body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if isOK(resp.StatusCode) {
		return nil
	}
	return decodeAPIError(resp)
}

func (c *Client) doPostNoBody(ctx context.Context, path string) error {
	return c.doPost(ctx, path, nil)
}

func doGet[T any](ctx context.Context, c *Client, path string, with404Ok bool) (T, error) {
	var zero T
	resp, err := c.do(ctx, "GET", path, nil)
	if err != nil {
		return zero, err
	}
	defer resp.Body.Close()
	if with404Ok && resp.StatusCode == 404 {
		return zero, nil
	}
	if resp.StatusCode != 200 {
		return zero, decodeAPIError(resp)
	}
	var out struct {
		Data T `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return zero, err
	}
	return out.Data, nil
}

func retryWait(attempt int, reset string) time.Duration {
	if reset != "" {
		if ts, err := strconv.ParseInt(reset, 10, 64); err == nil {
			if d := time.Until(time.Unix(ts, 0)); d > 0 && d <= time.Minute {
				return d
			}
		}
	}
	d := time.Duration(1<<uint(attempt)) * time.Second
	if d > maxRetryDelay {
		return maxRetryDelay
	}
	return d
}

func isOK(code int) bool {
	switch code {
	case http.StatusOK, http.StatusCreated, http.StatusAccepted, http.StatusNoContent:
		return true
	}
	return false
}

func (c *Client) ListDomains(ctx context.Context) ([]string, error) {
	return doGetList[string](ctx, c, "/domains")
}

func (c *Client) GetDomain(ctx context.Context, name string) (*GetDomainResponse, error) {
	return doGet[*GetDomainResponse](ctx, c, "/domains/"+name, true)
}

func (c *Client) CreateDomain(ctx context.Context, name string) (*CreateDomainResponse, error) {
	resp, err := c.do(ctx, "POST", "/domains", struct {
		Domain string `json:"domain"`
	}{name})
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 201 {
		return nil, decodeAPIError(resp)
	}
	var out struct {
		Data *CreateDomainResponse `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return out.Data, nil
}

func (c *Client) DeleteDomain(ctx context.Context, name string) error {
	return c.doDelete(ctx, "/domains/"+name)
}

func (c *Client) SetMailHosting(ctx context.Context, name string, enabled bool) error {
	return c.doPatch(ctx, "/domains/"+name+"/mail-status", struct {
		Enabled bool `json:"enabled"`
	}{enabled})
}

func (c *Client) GetCatchAll(ctx context.Context, domain string) (*CatchAll, error) {
	return doGet[*CatchAll](ctx, c, "/domains/"+domain+"/catch-all", true)
}

func (c *Client) SetCatchAll(ctx context.Context, domain, catchAllType, address string) error {
	body := struct {
		Type    string  `json:"type"`
		Address *string `json:"address,omitempty"`
	}{Type: catchAllType}
	if address != "" {
		body.Address = &address
	}
	return c.doPatch(ctx, "/domains/"+domain+"/catch-all", body)
}

func (c *Client) ListDomainPointers(ctx context.Context, domain string) ([]DomainPointer, error) {
	return doGetList[DomainPointer](ctx, c, "/domains/"+domain+"/pointers")
}

func (c *Client) GetDomainPointer(ctx context.Context, domain, pointer string) (*DomainPointer, error) {
	pointers, err := c.ListDomainPointers(ctx, domain)
	if err != nil {
		return nil, err
	}
	if pointers == nil {
		return nil, nil
	}
	for i := range pointers {
		if pointers[i].Pointer == pointer {
			return &pointers[i], nil
		}
	}
	return nil, nil
}

func (c *Client) CreateDomainPointer(ctx context.Context, domain, pointer string, alias bool) error {
	return c.doPost(ctx, "/domains/"+domain+"/pointers", struct {
		Pointer string `json:"pointer"`
		Alias   bool   `json:"alias"`
	}{pointer, alias})
}

func (c *Client) DeleteDomainPointer(ctx context.Context, domain, pointer string) error {
	return c.doDelete(ctx, "/domains/"+domain+"/pointers/"+pointer)
}

func (c *Client) ListEmailAccounts(ctx context.Context, domain string) ([]EmailAccount, error) {
	return doGetList[EmailAccount](ctx, c, "/domains/"+domain+"/email-accounts")
}

func (c *Client) GetEmailAccount(ctx context.Context, domain, user string) (*EmailAccount, error) {
	return doGet[*EmailAccount](ctx, c, "/domains/"+domain+"/email-accounts/"+user, true)
}

type CreateEmailAccountRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Quota    *int64 `json:"quota,omitempty"`
	Limit    *int64 `json:"limit,omitempty"`
}

func (c *Client) CreateEmailAccount(ctx context.Context, domain string, body CreateEmailAccountRequest) error {
	return c.doPost(ctx, "/domains/"+domain+"/email-accounts", body)
}

type UpdateEmailAccountRequest struct {
	Password *string `json:"password,omitempty"`
	Quota    *int64  `json:"quota,omitempty"`
	Limit    *int64  `json:"limit,omitempty"`
}

func (c *Client) UpdateEmailAccount(ctx context.Context, domain, user string, body UpdateEmailAccountRequest) error {
	return c.doPatch(ctx, "/domains/"+domain+"/email-accounts/"+user, body)
}

func (c *Client) DeleteEmailAccount(ctx context.Context, domain, user string) error {
	return c.doDelete(ctx, "/domains/"+domain+"/email-accounts/"+user)
}

func (c *Client) ListForwarders(ctx context.Context, domain string) ([]Forwarder, error) {
	return doGetList[Forwarder](ctx, c, "/domains/"+domain+"/forwarders")
}

func (c *Client) GetForwarder(ctx context.Context, domain, alias string) (*Forwarder, error) {
	forwarders, err := c.ListForwarders(ctx, domain)
	if err != nil {
		return nil, err
	}
	if forwarders == nil {
		return nil, nil
	}
	for i := range forwarders {
		if forwarders[i].Alias == alias {
			return &forwarders[i], nil
		}
	}
	return nil, nil
}

func (c *Client) CreateForwarder(ctx context.Context, domain, alias string, destinations []string) error {
	return c.doPost(ctx, "/domains/"+domain+"/forwarders", struct {
		Alias        string   `json:"alias"`
		Destinations []string `json:"destinations"`
	}{alias, destinations})
}

func (c *Client) DeleteForwarder(ctx context.Context, domain, alias string) error {
	return c.doDelete(ctx, "/domains/"+domain+"/forwarders/"+alias)
}

func (c *Client) GetDNS(ctx context.Context, domain string) (*DNSInfo, error) {
	return doGet[*DNSInfo](ctx, c, "/domains/"+domain+"/dns", true)
}

func (c *Client) ListResellerPackages(ctx context.Context) ([]string, error) {
	return doGetList[string](ctx, c, "/reseller/packages")
}

func (c *Client) ListResellerUsers(ctx context.Context) ([]string, error) {
	return doGetList[string](ctx, c, "/reseller/users")
}

func (c *Client) GetResellerPackage(ctx context.Context, name string) (*ResellerPackage, error) {
	return doGet[*ResellerPackage](ctx, c, "/reseller/packages/"+name, true)
}

type CreateResellerPackageRequest struct {
	Name            string  `json:"name"`
	Quota           *string `json:"quota,omitempty"`
	Domains         *string `json:"domains,omitempty"`
	EmailAccounts   *string `json:"email_accounts,omitempty"`
	EmailForwarders *string `json:"email_forwarders,omitempty"`
	DomainPointers  *string `json:"domain_pointers,omitempty"`
}

type UpdateResellerPackageRequest struct {
	Quota           *string `json:"quota,omitempty"`
	Domains         *string `json:"domains,omitempty"`
	EmailAccounts   *string `json:"email_accounts,omitempty"`
	EmailForwarders *string `json:"email_forwarders,omitempty"`
	DomainPointers  *string `json:"domain_pointers,omitempty"`
}

func (c *Client) CreateResellerPackage(ctx context.Context, body CreateResellerPackageRequest) error {
	return c.doPost(ctx, "/reseller/packages", body)
}

func (c *Client) UpdateResellerPackage(ctx context.Context, name string, body UpdateResellerPackageRequest) error {
	return c.doPatch(ctx, "/reseller/packages/"+name, body)
}

func (c *Client) DeleteResellerPackage(ctx context.Context, name string) error {
	return c.doDelete(ctx, "/reseller/packages/"+name)
}

func (c *Client) GetResellerUser(ctx context.Context, username string) (*ResellerUser, error) {
	return doGet[*ResellerUser](ctx, c, "/reseller/users/"+username, true)
}

type CreateResellerUserRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Package  string `json:"package"`
}

type UpdateResellerUserRequest struct {
	Quota    *string `json:"quota,omitempty"`
	Password *string `json:"password,omitempty"`
}

func (c *Client) CreateResellerUser(ctx context.Context, body CreateResellerUserRequest) error {
	return c.doPost(ctx, "/reseller/users", body)
}

func (c *Client) UpdateResellerUser(ctx context.Context, username string, body UpdateResellerUserRequest) error {
	return c.doPatch(ctx, "/reseller/users/"+username, body)
}

func (c *Client) DeleteResellerUser(ctx context.Context, username string) error {
	return c.doDelete(ctx, "/reseller/users/"+username)
}

func (c *Client) SuspendResellerUser(ctx context.Context, username string) error {
	return c.doPostNoBody(ctx, "/reseller/users/"+username+"/suspend")
}

func (c *Client) UnsuspendResellerUser(ctx context.Context, username string) error {
	return c.doPostNoBody(ctx, "/reseller/users/"+username+"/unsuspend")
}

func (c *Client) ChangeResellerUserPackage(ctx context.Context, username, packageName string) error {
	return c.doPatch(ctx, "/reseller/users/"+username+"/package", struct {
		Package string `json:"package"`
	}{packageName})
}

func (c *Client) GetSpamSettings(ctx context.Context, domain string) (*SpamSettings, error) {
	return doGet[*SpamSettings](ctx, c, "/domains/"+domain+"/spam/settings", true)
}

func (c *Client) UpdateSpamSettings(ctx context.Context, domain string, highScore int64) error {
	return c.doPatch(ctx, "/domains/"+domain+"/spam/settings", struct {
		HighScore int64 `json:"high_score"`
	}{highScore})
}

func (c *Client) ListSpamBlacklist(ctx context.Context, domain string) ([]string, error) {
	return doGetList[string](ctx, c, "/domains/"+domain+"/spam/blacklist")
}

func (c *Client) AddSpamBlacklistEntry(ctx context.Context, domain, entry string) error {
	return c.addSpamEntry(ctx, domain, "blacklist", entry)
}

func (c *Client) DeleteSpamBlacklistEntry(ctx context.Context, domain, entry string) error {
	return c.doDelete(ctx, "/domains/"+domain+"/spam/blacklist/"+url.PathEscape(entry))
}

func (c *Client) ListSpamWhitelist(ctx context.Context, domain string) ([]string, error) {
	return doGetList[string](ctx, c, "/domains/"+domain+"/spam/whitelist")
}

func (c *Client) AddSpamWhitelistEntry(ctx context.Context, domain, entry string) error {
	return c.addSpamEntry(ctx, domain, "whitelist", entry)
}

func (c *Client) DeleteSpamWhitelistEntry(ctx context.Context, domain, entry string) error {
	return c.doDelete(ctx, "/domains/"+domain+"/spam/whitelist/"+url.PathEscape(entry))
}

func (c *Client) addSpamEntry(ctx context.Context, domain, list, entry string) error {
	return c.doPost(ctx, "/domains/"+domain+"/spam/"+list, struct {
		Entry string `json:"entry"`
	}{entry})
}

func (c *Client) GetVerificationKey(ctx context.Context) (*VerificationKey, error) {
	return doGet[*VerificationKey](ctx, c, "/verification-key", false)
}

func (c *Client) GetQuota(ctx context.Context) (*Quota, error) {
	resp, err := c.do(ctx, "GET", "/quota", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, decodeAPIError(resp)
	}
	var out Quota
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) GetEmailQuota(ctx context.Context) (*EmailQuota, error) {
	return doGet[*EmailQuota](ctx, c, "/quota/email", false)
}
