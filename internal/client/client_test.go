package client

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func newTestClient(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	ts := httptest.NewServer(h)
	t.Cleanup(ts.Close)
	return &Client{
		baseURL:  ts.URL,
		server:   "test-server.example",
		username: "test-user",
		apiKey:   "test-key",
		http:     &http.Client{Timeout: 5 * time.Second},
	}
}

func TestClient_SendsAuthHeaders(t *testing.T) {
	var (
		gotServer   string
		gotUsername string
		gotAPIKey   string
	)
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotServer = r.Header.Get("X-Server")
		gotUsername = r.Header.Get("X-Username")
		gotAPIKey = r.Header.Get("X-API-Key")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"data":["example.com"]}`))
	})
	if _, err := c.ListDomains(context.Background()); err != nil {
		t.Fatalf("ListDomains: %v", err)
	}
	if gotServer != "test-server.example" {
		t.Errorf("X-Server = %q, want test-server.example", gotServer)
	}
	if gotUsername != "test-user" {
		t.Errorf("X-Username = %q, want test-user", gotUsername)
	}
	if gotAPIKey != "test-key" {
		t.Errorf("X-API-Key = %q, want test-key", gotAPIKey)
	}
}

func TestClient_DecodesAPIErrorEnvelope(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte(`{"success":false,"error":{"code":"VALIDATION_ERROR","message":"invalid domain","field":"domain"}}`))
	})

	_, err := c.CreateDomain(context.Background(), "bad..name")
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error %T is not *APIError: %v", err, err)
	}
	if apiErr.Code != "VALIDATION_ERROR" {
		t.Errorf("Code = %q, want VALIDATION_ERROR", apiErr.Code)
	}
	if apiErr.Field != "domain" {
		t.Errorf("Field = %q, want domain", apiErr.Field)
	}
	if apiErr.HTTPStatus != http.StatusUnprocessableEntity {
		t.Errorf("HTTPStatus = %d, want 422", apiErr.HTTPStatus)
	}
}

func TestClient_404OnGetIsTreatedAsNotFound(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":{"code":"NOT_FOUND","message":"no such domain"}}`))
	})

	d, err := c.GetDomain(context.Background(), "missing.example")
	if err != nil {
		t.Fatalf("GetDomain: unexpected error: %v", err)
	}
	if d != nil {
		t.Errorf("GetDomain on 404 = %+v, want nil", d)
	}
}

func TestClient_RetriesOn429ThenSucceeds(t *testing.T) {
	var calls atomic.Int32
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		n := calls.Add(1)
		if n == 1 {
			// Reset 1s in the future — well under retryWait's minute cap.
			w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(time.Now().Add(time.Second).Unix(), 10))
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"data":["example.com"]}`))
	})

	out, err := c.ListDomains(context.Background())
	if err != nil {
		t.Fatalf("ListDomains: %v", err)
	}
	if got := calls.Load(); got != 2 {
		t.Errorf("calls = %d, want 2", got)
	}
	if len(out) != 1 || out[0] != "example.com" {
		t.Errorf("ListDomains = %v, want [example.com]", out)
	}
}

func TestClient_RetriesOn5xxThenSucceeds(t *testing.T) {
	var calls atomic.Int32
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) < 3 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"data":["example.com"]}`))
	})

	if _, err := c.ListDomains(context.Background()); err != nil {
		t.Fatalf("ListDomains: %v", err)
	}
	if got := calls.Load(); got != 3 {
		t.Errorf("calls = %d, want 3", got)
	}
}

func TestClient_ExhaustedRetriesReturnsTypedAPIError(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"error":{"code":"SERVER_ERROR","message":"down for maintenance"}}`))
	})

	// retryWait honors X-RateLimit-Reset when in [1s, 1m]; without it the
	// fallback is exponential starting at 1s. To keep the test fast, swap
	// the client's HTTP timeout in for a short ceiling — but we can't easily
	// shorten retryWait without surgery. Instead, run with the default and
	// accept the few-second delay: the test is still O(seconds), not O(min).
	_, err := c.ListDomains(context.Background())
	if err == nil {
		t.Fatal("expected error after exhausted retries, got nil")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("exhausted-retries error is not *APIError: %T %v", err, err)
	}
	if apiErr.Code != "SERVER_ERROR" {
		t.Errorf("Code = %q, want SERVER_ERROR", apiErr.Code)
	}
	if apiErr.HTTPStatus != http.StatusServiceUnavailable {
		t.Errorf("HTTPStatus = %d, want 503", apiErr.HTTPStatus)
	}
}

func TestClient_ContextCancelledDuringRetry(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	})

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	_, err := c.ListDomains(ctx)
	if err == nil {
		t.Fatal("expected context error, got nil")
	}
	if !errors.Is(err, context.DeadlineExceeded) && !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.DeadlineExceeded or context.Canceled", err)
	}
}

func TestClient_MalformedErrorBodyStillReturnsAPIError(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`not json at all{{{`))
	})

	_, err := c.GetDomain(context.Background(), "anything")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error is not *APIError: %T %v", err, err)
	}
	if apiErr.Code != "UNKNOWN" {
		t.Errorf("Code = %q, want UNKNOWN", apiErr.Code)
	}
	if apiErr.HTTPStatus != http.StatusBadRequest {
		t.Errorf("HTTPStatus = %d, want 400", apiErr.HTTPStatus)
	}
	// Message should mention the decode failure so debugging isn't blind.
	if !strings.Contains(apiErr.Message, "decode") {
		t.Errorf("Message = %q, want it to mention the decode failure", apiErr.Message)
	}
}

func TestClient_PostSendsJSONBody(t *testing.T) {
	var (
		gotContentType string
		gotBody        string
	)
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotContentType = r.Header.Get("Content-Type")
		buf := make([]byte, r.ContentLength)
		if _, err := r.Body.Read(buf); err != nil && err.Error() != "EOF" {
			t.Errorf("read body: %v", err)
		}
		gotBody = string(buf)
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"data":{"ssl_enabled":true}}`))
	})

	if _, err := c.CreateDomain(context.Background(), "example.com"); err != nil {
		t.Fatalf("CreateDomain: %v", err)
	}
	if gotContentType != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", gotContentType)
	}
	if want := `{"domain":"example.com"}`; gotBody != want {
		t.Errorf("body = %q, want %q", gotBody, want)
	}
}
