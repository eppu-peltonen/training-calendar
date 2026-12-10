// Package garmin is a small client for the Garmin Personal API. It knows the API's paths and
// wire shapes; callers get typed values. The API key stays inside the client.
package garmin

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

// BaseURL is the Personal API's address.
const BaseURL = "https://personal.connectapi.garmin.com"

const (
	tokenPath = "/personalapitoken-service/personal-api/personal-api-key/token"
	// tokenLifetime is how long Garmin's access token is valid and how long it is reused.
	tokenLifetime = 24 * time.Hour
	// tokenMargin renews the token a little before Garmin expires it.
	tokenMargin = time.Minute
)

// Config is what a Client needs.
type Config struct {
	BaseURL string // BaseURL in production, a fake server in tests
	Key     string // the personal API key from Garmin Connect's settings
	HTTP    *http.Client
	Now     func() time.Time
}

// Client calls the Personal API, exchanging the key for a token once per token lifetime.
type Client struct {
	cfg Config

	mu      sync.Mutex
	token   string
	expires time.Time
}

// New returns a client for cfg.
func New(cfg Config) *Client {
	if cfg.HTTP == nil {
		cfg.HTTP = &http.Client{Timeout: 30 * time.Second}
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	return &Client{cfg: cfg}
}

// accessToken returns the cached token, or exchanges the key for a new one when it has expired.
func (c *Client) accessToken(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.cfg.Now()
	if c.token != "" && now.Before(c.expires) {
		return c.token, nil
	}
	token, err := c.exchangeKey(ctx)
	if err != nil {
		return "", err
	}
	c.token, c.expires = token, now.Add(tokenLifetime-tokenMargin)
	return token, nil
}

// exchangeKey trades the key for an access token. Garmin wants the key in an
// "Authorization: ApiKey <key>" header and answers with the token itself as plain text.
func (c *Client) exchangeKey(ctx context.Context) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.BaseURL+tokenPath, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "ApiKey "+c.cfg.Key)
	req.Header.Set("Accept", "*/*")
	body, err := c.send(req)
	if err != nil {
		return "", fmt.Errorf("exchange the Garmin key for a token (check that GARMIN_API_KEY is current in Garmin Connect's settings): %w", err)
	}
	token := string(bytes.TrimSpace(body))
	if token == "" || strings.ContainsAny(token, " \t\r\n") {
		return "", errors.New("garmin answered the token request without a token; check the key in Garmin Connect's settings")
	}
	return token, nil
}

// get fetches path with the access token and decodes the JSON answer into out.
func (c *Client) get(ctx context.Context, path string, out any) error {
	token, err := c.accessToken(ctx)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.cfg.BaseURL+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	return c.do(req, out)
}

func (c *Client) do(req *http.Request, out any) error {
	req.Header.Set("Accept", "application/json")
	body, err := c.send(req)
	if err != nil {
		return err
	}
	if body == nil {
		return nil // 204 No Content: nothing to decode, out stays empty
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("%s %s: read Garmin's answer: %w", req.Method, req.URL.Path, err)
	}
	return nil
}

// ErrRateLimited is in the error of a request Garmin refused with 429 Too Many Requests: the
// account made more requests in a short time than Garmin allows, and a later one will pass.
var ErrRateLimited = errors.New("garmin's rate limit")

// maxAnswer caps how much of one answer is read; Garmin's largest answers are well under it.
const maxAnswer = 64 << 20

// send makes the request and returns the body of a 200 answer, or nil for 204 No Content,
// which Garmin answers for a range it has no daily data for, such as HRV before the watch
// measured it.
func (c *Client) send(req *http.Request) ([]byte, error) {
	resp, err := c.cfg.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s %s: %w", req.Method, req.URL.Path, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusNoContent {
		return nil, nil
	}
	if resp.StatusCode != http.StatusOK {
		snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 200))
		err := fmt.Errorf("%s %s: Garmin answered %s: %s", req.Method, req.URL.Path, resp.Status, bytes.TrimSpace(snippet))
		if resp.StatusCode == http.StatusTooManyRequests {
			err = fmt.Errorf("%w: %w", ErrRateLimited, err)
		}
		return nil, err
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxAnswer))
	if err != nil {
		return nil, fmt.Errorf("%s %s: read Garmin's answer: %w", req.Method, req.URL.Path, err)
	}
	return body, nil
}
