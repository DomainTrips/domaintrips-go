// Package domaintrips is the official Go client for the DomainTrips API:
// WHOIS, DNS, SSL, email, security and SEO checks for any domain, URL or IP.
//
// Create an API key at https://domaintrips.com/api-keys.
package domaintrips

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	// DefaultBaseURL is the DomainTrips customer API.
	DefaultBaseURL = "https://api.domaintrips.com/v1"
	// Version is the version of this client.
	Version = "0.1.0"

	maxResponse = 32 << 20
)

// ErrNoAPIKey is returned when the client has no API key.
var ErrNoAPIKey = errors.New("domaintrips: an API key is required; create one at https://domaintrips.com/api-keys")

// Client calls the DomainTrips API. It is safe for concurrent use.
type Client struct {
	apiKey    string
	baseURL   string
	userAgent string
	http      *http.Client
}

// Option changes a Client.
type Option func(*Client)

// WithBaseURL points the client at another API address.
func WithBaseURL(u string) Option {
	return func(c *Client) { c.baseURL = strings.TrimRight(u, "/") }
}

// WithHTTPClient replaces the default HTTP client, which times out after 120 seconds.
func WithHTTPClient(h *http.Client) Option {
	return func(c *Client) {
		if h != nil {
			c.http = h
		}
	}
}

// WithUserAgent adds your application name to the User-Agent header.
func WithUserAgent(ua string) Option {
	return func(c *Client) {
		if ua = strings.TrimSpace(ua); ua != "" {
			c.userAgent = ua + " " + c.userAgent
		}
	}
}

// New returns a client that authenticates with apiKey.
func New(apiKey string, opts ...Option) *Client {
	c := &Client{
		apiKey:    strings.TrimSpace(apiKey),
		baseURL:   DefaultBaseURL,
		userAgent: "domaintrips-go/" + Version,
		http:      &http.Client{Timeout: 120 * time.Second},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// Credits describes what a call cost.
type Credits struct {
	Charged   int  `json:"charged"`
	Remaining *int `json:"remaining,omitempty"`
}

// Result is a successful tool call.
type Result struct {
	// Data is the tool's answer as raw JSON. Use Decode to read it into a struct or map.
	Data      json.RawMessage `json:"data"`
	Cached    bool            `json:"cached"`
	Credits   *Credits        `json:"credits"`
	RequestID string          `json:"request_id"`
}

// Decode unmarshals Data into v.
func (r *Result) Decode(v any) error {
	return json.Unmarshal(r.Data, v)
}

// Error is returned when the API answers with a status other than 200.
// Failed calls are not charged.
type Error struct {
	StatusCode int
	Code       string
	Message    string
	RequestID  string
	// RetryAfter is set when the API asks you to wait, for example after a rate limit.
	RetryAfter time.Duration
	Body       []byte
}

func (e *Error) Error() string {
	msg := e.Message
	if msg == "" {
		msg = http.StatusText(e.StatusCode)
	}
	if e.Code != "" {
		return fmt.Sprintf("domaintrips: %s (%s, HTTP %d)", msg, e.Code, e.StatusCode)
	}
	return fmt.Sprintf("domaintrips: %s (HTTP %d)", msg, e.StatusCode)
}

// Call runs any DomainTrips tool by its name, for example "whois-lookup" or
// "ssl-checker". input is encoded as the JSON body; pass a map or a struct.
// The tool names and their inputs are listed at https://domaintrips.com/docs.
func (c *Client) Call(ctx context.Context, tool string, input any) (*Result, error) {
	if c.apiKey == "" {
		return nil, ErrNoAPIKey
	}
	tool = strings.TrimSpace(tool)
	if tool == "" || strings.Contains(tool, "/") {
		return nil, fmt.Errorf("domaintrips: invalid tool name %q", tool)
	}
	if input == nil {
		input = struct{}{}
	}
	body, err := json.Marshal(input)
	if err != nil {
		return nil, fmt.Errorf("domaintrips: encode input: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/tools/"+url.PathEscape(tool), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-API-Key", c.apiKey)
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResponse))
	if err != nil {
		return nil, fmt.Errorf("domaintrips: read response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, newError(resp, raw)
	}

	var out Result
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("domaintrips: decode response: %w", err)
	}
	return &out, nil
}

func newError(resp *http.Response, raw []byte) *Error {
	e := &Error{StatusCode: resp.StatusCode, Body: raw}
	var head struct {
		Error     string `json:"error"`
		Code      string `json:"code"`
		RequestID string `json:"request_id"`
	}
	if json.Unmarshal(raw, &head) == nil {
		e.Message, e.Code, e.RequestID = head.Error, head.Code, head.RequestID
	}
	if s := resp.Header.Get("Retry-After"); s != "" {
		if n, err := strconv.Atoi(s); err == nil && n > 0 {
			e.RetryAfter = time.Duration(n) * time.Second
		}
	}
	return e
}
