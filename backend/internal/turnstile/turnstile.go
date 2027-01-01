// Package turnstile は Cloudflare Turnstile のトークンを検証する（Bot 対策）。
package turnstile

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const siteverifyURL = "https://challenges.cloudflare.com/turnstile/v0/siteverify"

// Client は siteverify API を呼ぶ。
type Client struct {
	secret string
	url    string
	http   *http.Client
}

// New は Client を作る。
func New(secret string) *Client {
	return &Client{secret: secret, url: siteverifyURL, http: &http.Client{Timeout: 5 * time.Second}}
}

// Verify はトークンが正しいかを返す。通信のエラーは error で返す。
func (c *Client) Verify(ctx context.Context, token, remoteIP string) (bool, error) {
	if token == "" || len(token) > 2048 {
		return false, nil
	}
	form := url.Values{"secret": {c.secret}, "response": {token}}
	if remoteIP != "" {
		form.Set("remoteip", remoteIP)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, strings.NewReader(form.Encode()))
	if err != nil {
		return false, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := c.http.Do(req)
	if err != nil {
		return false, fmt.Errorf("turnstile: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("turnstile: status %d", resp.StatusCode)
	}
	var body struct {
		Success bool `json:"success"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&body); err != nil {
		return false, fmt.Errorf("turnstile: %w", err)
	}
	return body.Success, nil
}
