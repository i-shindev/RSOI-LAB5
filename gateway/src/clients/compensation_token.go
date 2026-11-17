package clients

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"gateway/src/domain"
	"lab5/auth"
)

type CompensationTokens struct {
	endpoint string
	form     string
	http     *http.Client

	mu        sync.Mutex
	token     string
	refreshAt time.Time
}

func NewCompensationTokens(issuer, audience, clientID, clientSecret string, timeout time.Duration) (*CompensationTokens, error) {
	base, err := url.Parse(issuer)
	if err != nil || base.Scheme != "https" || base.Hostname() == "" || base.User != nil || base.RawQuery != "" || base.Fragment != "" {
		return nil, errors.New("a valid HTTPS OIDC_ISSUER is required for compensation tokens")
	}
	return &CompensationTokens{
		endpoint: base.JoinPath("oauth", "token").String(),
		form: url.Values{
			"grant_type":    {"client_credentials"},
			"client_id":     {clientID},
			"client_secret": {clientSecret},
			"audience":      {audience},
			"scope":         {auth.CompensationScope},
		}.Encode(),
		http: &http.Client{
			Timeout: timeout,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}, nil
}

func (c *CompensationTokens) Token(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return "", err
	}
	started := time.Now()
	if started.Before(c.refreshAt) {
		return c.token, nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, strings.NewReader(c.form))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("request compensation token: %w: %w", domain.ErrServiceUnavailable, err)
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusTooManyRequests || res.StatusCode >= 500 {
		return "", fmt.Errorf("Auth0 returned %d for compensation token: %w", res.StatusCode, domain.ErrServiceUnavailable)
	}
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Auth0 rejected compensation token request with status %d", res.StatusCode)
	}

	var payload struct {
		AccessToken string `json:"access_token"`
		TokenType   string `json:"token_type"`
		ExpiresIn   int64  `json:"expires_in"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 32<<10)).Decode(&payload); err != nil ||
		payload.AccessToken == "" || !strings.EqualFold(payload.TokenType, "Bearer") ||
		payload.ExpiresIn <= 0 || payload.ExpiresIn > int64((1<<63-1)/time.Second) {
		return "", errors.New("Auth0 returned an invalid compensation token response")
	}
	validFor := time.Duration(payload.ExpiresIn) * time.Second
	c.refreshAt = started.Add(validFor - min(30*time.Second, validFor/10))
	c.token = payload.AccessToken
	return c.token, nil
}
