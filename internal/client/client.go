package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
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
	resp, err := c.do(ctx, "GET", "/domains", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, decodeAPIError(resp)
	}
	var out struct {
		Data []string `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return out.Data, nil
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
	resp, err := c.do(ctx, "DELETE", "/domains/"+name, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 204 || resp.StatusCode == 404 {
		return nil
	}
	return decodeAPIError(resp)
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
