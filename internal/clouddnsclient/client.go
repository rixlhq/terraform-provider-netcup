// Package clouddnsclient implements netcup's CloudDNS REST API.
package clouddnsclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ErrDomainNotFound reports a domain that no longer exists or is not visible to the API key.
var ErrDomainNotFound = errors.New("CloudDNS domain does not exist or is not visible to this API key")

// Client authenticates CloudDNS requests independently of the CCP and SCP APIs.
type Client struct {
	key     string
	baseURL string
	http    *http.Client
	backoff time.Duration
}

// ErrNotConfigured is returned when a request is made without a configured client.
var ErrNotConfigured = errors.New("missing CloudDNS credentials: configure clouddns_api_key or NETCUP_CLOUDDNS_API_KEY")

// New creates a client. Empty baseURL selects https://api.netcup.com.
// Redirects are rejected, reads are retried and writes are never automatically retried.
func New(key, baseURL string, httpClient *http.Client) (*Client, error) {
	if strings.TrimSpace(key) == "" {
		return nil, errors.New("CloudDNS API key is required")
	}
	if baseURL == "" {
		baseURL = "https://api.netcup.com"
	}
	parsed, err := url.Parse(baseURL)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return nil, errors.New("CloudDNS base URL must be an HTTP(S) URL without credentials, query or fragment")
	}
	transport := http.Client{Timeout: 30 * time.Second}
	if httpClient != nil {
		transport = *httpClient
	}
	transport.CheckRedirect = func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }
	return &Client{key: key, baseURL: strings.TrimRight(baseURL, "/"), http: &transport, backoff: initialBackoff}, nil
}

type envelope struct {
	Success *bool     `json:"success"`
	Errors  []Message `json:"errors"`
	Meta    *struct {
		Pagination *struct {
			NextPage int `json:"nextPage"`
		} `json:"pagination"`
	} `json:"meta"`
	Result json.RawMessage `json:"result"`
}

// Message is a structured diagnostic returned by netcup.
type Message struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// APIError preserves HTTP status and netcup error codes, including HTTP 400 authentication errors.
type APIError struct {
	StatusCode int
	Messages   []Message
}

func (e *APIError) Error() string {
	details := make([]string, 0, len(e.Messages))
	for _, message := range e.Messages {
		details = append(details, message.Code+": "+message.Message)
	}
	return fmt.Sprintf("CloudDNS API HTTP %d: %s", e.StatusCode, strings.Join(details, "; "))
}

func (c *Client) request(ctx context.Context, method, path string, body any) (envelope, error) {
	if c == nil {
		return envelope{}, ErrNotConfigured
	}
	if method == http.MethodGet {
		return c.getWithRetry(ctx, path)
	}
	var encoded []byte
	if body != nil {
		var err error
		if encoded, err = json.Marshal(body); err != nil {
			return envelope{}, fmt.Errorf("encode CloudDNS request: %w", err)
		}
	}
	result, _, err := c.attempt(ctx, method, path, encoded)
	return result, err
}

func (c *Client) attempt(ctx context.Context, method, path string, body []byte) (envelope, retryHint, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return envelope{}, retryHint{}, fmt.Errorf("create CloudDNS request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.key)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	response, err := c.http.Do(req)
	if err != nil {
		return envelope{}, retryHint{retry: ctx.Err() == nil}, fmt.Errorf("CloudDNS request: %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	data, err := io.ReadAll(io.LimitReader(response.Body, 16<<20))
	if err != nil {
		return envelope{}, retryHint{retry: ctx.Err() == nil}, fmt.Errorf("read CloudDNS response (HTTP %d): %w", response.StatusCode, err)
	}
	hint := retryHint{retry: response.StatusCode == http.StatusTooManyRequests || response.StatusCode >= http.StatusInternalServerError}
	if hint.retry {
		hint.after = parseRetryAfter(response.Header.Get("Retry-After"))
	}
	if method == http.MethodDelete && response.StatusCode == http.StatusNoContent {
		return envelope{}, hint, nil
	}
	result, err := c.decode(response.StatusCode, data)
	return result, hint, err
}

func (c *Client) decode(status int, data []byte) (envelope, error) {
	var result envelope
	if err := json.NewDecoder(bytes.NewReader(data)).Decode(&result); err != nil {
		return result, fmt.Errorf("invalid CloudDNS response (HTTP %d)", status)
	}
	if status < 200 || status >= 300 || result.Success == nil || !*result.Success {
		messages := make([]Message, len(result.Errors))
		for i, message := range result.Errors {
			messages[i] = Message{Code: strings.ReplaceAll(message.Code, c.key, "[redacted]"), Message: strings.ReplaceAll(message.Message, c.key, "[redacted]")}
		}
		return result, &APIError{StatusCode: status, Messages: messages}
	}
	if len(result.Result) == 0 || string(result.Result) == "null" {
		return result, errors.New("CloudDNS response has no result")
	}
	return result, nil
}
