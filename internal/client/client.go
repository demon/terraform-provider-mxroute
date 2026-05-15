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

const baseURL = "https://api.mxroute.com"

type Client struct {
	server   string
	username string
	apiKey   string
	http     *http.Client
}

func New(server, username, apiKey string) *Client {
	return &Client{
		server:   server,
		username: username,
		apiKey:   apiKey,
		http:     &http.Client{},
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

	const maxAttempts = 5
	for attempt := 0; attempt < maxAttempts; attempt++ {
		req, err := http.NewRequestWithContext(ctx, method, baseURL+path, bytes.NewReader(buf))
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

		resp.Body.Close()
		if attempt == maxAttempts-1 {
			return nil, fmt.Errorf("%s %s: HTTP %d after %d attempts", method, path, resp.StatusCode, maxAttempts)
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(retryWait(attempt, resp.Header.Get("X-RateLimit-Reset"))):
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

func doList[T any](ctx context.Context, c *Client, path string) ([]T, error) {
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

func retryWait(attempt int, reset string) time.Duration {
	if reset != "" {
		if ts, err := strconv.ParseInt(reset, 10, 64); err == nil {
			if d := time.Until(time.Unix(ts, 0)); d > 0 && d <= time.Minute {
				return d
			}
		}
	}
	d := time.Duration(1<<uint(attempt)) * time.Second
	if d > 30*time.Second {
		return 30 * time.Second
	}
	return d
}

func (c *Client) ListDomains(ctx context.Context) ([]string, error) {
	return doList[string](ctx, c, "/domains")
}

func (c *Client) GetDomain(ctx context.Context, name string) (*Domain, error) {
	resp, err := c.do(ctx, "GET", "/domains/"+name, nil)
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
		Data *Domain `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return out.Data, nil
}

func (c *Client) CreateDomain(ctx context.Context, name string) (sslEnabled bool, err error) {
	resp, err := c.do(ctx, "POST", "/domains", struct {
		Domain string `json:"domain"`
	}{name})
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 201 {
		return false, decodeAPIError(resp)
	}
	var out struct {
		Data struct {
			SSLEnabled bool `json:"ssl_enabled"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return false, err
	}
	return out.Data.SSLEnabled, nil
}

func (c *Client) DeleteDomain(ctx context.Context, name string) error {
	return c.doDelete(ctx, "/domains/"+name)
}

func (c *Client) SetMailHosting(ctx context.Context, name string, enabled bool) error {
	resp, err := c.do(ctx, "PATCH", "/domains/"+name+"/mail-status", struct {
		Enabled bool `json:"enabled"`
	}{enabled})
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 200 {
		return nil
	}
	return decodeAPIError(resp)
}

func (c *Client) GetCatchAll(ctx context.Context, domain string) (*CatchAll, error) {
	resp, err := c.do(ctx, "GET", "/domains/"+domain+"/catch-all", nil)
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
		Data *CatchAll `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return out.Data, nil
}

func (c *Client) SetCatchAll(ctx context.Context, domain, catchAllType, address string) error {
	body := struct {
		Type    string  `json:"type"`
		Address *string `json:"address,omitempty"`
	}{Type: catchAllType}
	if address != "" {
		body.Address = &address
	}
	resp, err := c.do(ctx, "PATCH", "/domains/"+domain+"/catch-all", body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 200 {
		return nil
	}
	return decodeAPIError(resp)
}

func (c *Client) ListDomainPointers(ctx context.Context, domain string) ([]DomainPointer, error) {
	return doList[DomainPointer](ctx, c, "/domains/"+domain+"/pointers")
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
	resp, err := c.do(ctx, "POST", "/domains/"+domain+"/pointers", struct {
		Pointer string `json:"pointer"`
		Alias   bool   `json:"alias"`
	}{pointer, alias})
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 201 || resp.StatusCode == 200 {
		return nil
	}
	return decodeAPIError(resp)
}

func (c *Client) DeleteDomainPointer(ctx context.Context, domain, pointer string) error {
	return c.doDelete(ctx, "/domains/"+domain+"/pointers/"+pointer)
}

func (c *Client) ListEmailAccounts(ctx context.Context, domain string) ([]EmailAccount, error) {
	return doList[EmailAccount](ctx, c, "/domains/"+domain+"/email-accounts")
}

func (c *Client) GetEmailAccount(ctx context.Context, domain, user string) (*EmailAccount, error) {
	resp, err := c.do(ctx, "GET", "/domains/"+domain+"/email-accounts/"+user, nil)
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
		Data *EmailAccount `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return out.Data, nil
}

type CreateEmailAccountRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Quota    *int64 `json:"quota,omitempty"`
	Limit    *int64 `json:"limit,omitempty"`
}

func (c *Client) CreateEmailAccount(ctx context.Context, domain string, body CreateEmailAccountRequest) error {
	resp, err := c.do(ctx, "POST", "/domains/"+domain+"/email-accounts", body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 201 || resp.StatusCode == 200 {
		return nil
	}
	return decodeAPIError(resp)
}

type UpdateEmailAccountRequest struct {
	Password *string `json:"password,omitempty"`
	Quota    *int64  `json:"quota,omitempty"`
	Limit    *int64  `json:"limit,omitempty"`
}

func (c *Client) UpdateEmailAccount(ctx context.Context, domain, user string, body UpdateEmailAccountRequest) error {
	resp, err := c.do(ctx, "PATCH", "/domains/"+domain+"/email-accounts/"+user, body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 200 || resp.StatusCode == 204 {
		return nil
	}
	return decodeAPIError(resp)
}

func (c *Client) DeleteEmailAccount(ctx context.Context, domain, user string) error {
	return c.doDelete(ctx, "/domains/"+domain+"/email-accounts/"+user)
}

func (c *Client) ListForwarders(ctx context.Context, domain string) ([]Forwarder, error) {
	return doList[Forwarder](ctx, c, "/domains/"+domain+"/forwarders")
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
	resp, err := c.do(ctx, "POST", "/domains/"+domain+"/forwarders", struct {
		Alias        string   `json:"alias"`
		Destinations []string `json:"destinations"`
	}{alias, destinations})
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 201 || resp.StatusCode == 200 {
		return nil
	}
	return decodeAPIError(resp)
}

func (c *Client) DeleteForwarder(ctx context.Context, domain, alias string) error {
	return c.doDelete(ctx, "/domains/"+domain+"/forwarders/"+alias)
}

func (c *Client) GetDNS(ctx context.Context, domain string) (*DNSInfo, error) {
	resp, err := c.do(ctx, "GET", "/domains/"+domain+"/dns", nil)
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
		Data *DNSInfo `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return out.Data, nil
}

func (c *Client) ListResellerPackages(ctx context.Context) ([]string, error) {
	return doList[string](ctx, c, "/reseller/packages")
}

func (c *Client) ListResellerUsers(ctx context.Context) ([]string, error) {
	return doList[string](ctx, c, "/reseller/users")
}

func (c *Client) GetResellerPackage(ctx context.Context, name string) (*ResellerPackage, error) {
	resp, err := c.do(ctx, "GET", "/reseller/packages/"+name, nil)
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
		Data *ResellerPackage `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return out.Data, nil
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
	resp, err := c.do(ctx, "POST", "/reseller/packages", body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 201 || resp.StatusCode == 200 {
		return nil
	}
	return decodeAPIError(resp)
}

func (c *Client) UpdateResellerPackage(ctx context.Context, name string, body UpdateResellerPackageRequest) error {
	resp, err := c.do(ctx, "PATCH", "/reseller/packages/"+name, body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 200 || resp.StatusCode == 204 {
		return nil
	}
	return decodeAPIError(resp)
}

func (c *Client) DeleteResellerPackage(ctx context.Context, name string) error {
	return c.doDelete(ctx, "/reseller/packages/"+name)
}

func (c *Client) GetResellerUser(ctx context.Context, username string) (*ResellerUser, error) {
	resp, err := c.do(ctx, "GET", "/reseller/users/"+username, nil)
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
		Data *ResellerUser `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return out.Data, nil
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
	resp, err := c.do(ctx, "POST", "/reseller/users", body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 201 || resp.StatusCode == 200 {
		return nil
	}
	return decodeAPIError(resp)
}

func (c *Client) UpdateResellerUser(ctx context.Context, username string, body UpdateResellerUserRequest) error {
	resp, err := c.do(ctx, "PATCH", "/reseller/users/"+username, body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 200 || resp.StatusCode == 204 {
		return nil
	}
	return decodeAPIError(resp)
}

func (c *Client) DeleteResellerUser(ctx context.Context, username string) error {
	return c.doDelete(ctx, "/reseller/users/"+username)
}

func (c *Client) SuspendResellerUser(ctx context.Context, username string) error {
	return c.postNoBody(ctx, "/reseller/users/"+username+"/suspend")
}

func (c *Client) UnsuspendResellerUser(ctx context.Context, username string) error {
	return c.postNoBody(ctx, "/reseller/users/"+username+"/unsuspend")
}

func (c *Client) ChangeResellerUserPackage(ctx context.Context, username, packageName string) error {
	resp, err := c.do(ctx, "PATCH", "/reseller/users/"+username+"/package", struct {
		Package string `json:"package"`
	}{packageName})
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 200 || resp.StatusCode == 204 {
		return nil
	}
	return decodeAPIError(resp)
}

func (c *Client) postNoBody(ctx context.Context, path string) error {
	resp, err := c.do(ctx, "POST", path, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 200 || resp.StatusCode == 201 || resp.StatusCode == 204 {
		return nil
	}
	return decodeAPIError(resp)
}

func (c *Client) GetSpamSettings(ctx context.Context, domain string) (*SpamSettings, error) {
	resp, err := c.do(ctx, "GET", "/domains/"+domain+"/spam/settings", nil)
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
		Data *SpamSettings `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return out.Data, nil
}

func (c *Client) UpdateSpamSettings(ctx context.Context, domain string, highScore int64) error {
	resp, err := c.do(ctx, "PATCH", "/domains/"+domain+"/spam/settings", struct {
		HighScore int64 `json:"high_score"`
	}{highScore})
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 200 || resp.StatusCode == 204 {
		return nil
	}
	return decodeAPIError(resp)
}

func (c *Client) ListSpamBlacklist(ctx context.Context, domain string) ([]string, error) {
	return doList[string](ctx, c, "/domains/"+domain+"/spam/blacklist")
}

func (c *Client) AddSpamBlacklistEntry(ctx context.Context, domain, entry string) error {
	return c.addSpamEntry(ctx, domain, "blacklist", entry)
}

func (c *Client) DeleteSpamBlacklistEntry(ctx context.Context, domain, entry string) error {
	return c.doDelete(ctx, "/domains/"+domain+"/spam/blacklist/"+url.PathEscape(entry))
}

func (c *Client) ListSpamWhitelist(ctx context.Context, domain string) ([]string, error) {
	return doList[string](ctx, c, "/domains/"+domain+"/spam/whitelist")
}

func (c *Client) AddSpamWhitelistEntry(ctx context.Context, domain, entry string) error {
	return c.addSpamEntry(ctx, domain, "whitelist", entry)
}

func (c *Client) DeleteSpamWhitelistEntry(ctx context.Context, domain, entry string) error {
	return c.doDelete(ctx, "/domains/"+domain+"/spam/whitelist/"+url.PathEscape(entry))
}

func (c *Client) addSpamEntry(ctx context.Context, domain, list, entry string) error {
	resp, err := c.do(ctx, "POST", "/domains/"+domain+"/spam/"+list, struct {
		Entry string `json:"entry"`
	}{entry})
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 201 || resp.StatusCode == 200 {
		return nil
	}
	return decodeAPIError(resp)
}

func (c *Client) GetVerificationKey(ctx context.Context) (*VerificationKey, error) {
	resp, err := c.do(ctx, "GET", "/verification-key", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, decodeAPIError(resp)
	}
	var out struct {
		Data *VerificationKey `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return out.Data, nil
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
	resp, err := c.do(ctx, "GET", "/quota/email", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, decodeAPIError(resp)
	}
	var out struct {
		Data *EmailQuota `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return out.Data, nil
}
