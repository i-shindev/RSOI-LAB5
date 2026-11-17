package clients

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"gateway/src/domain"
	"lab5/auth"
)

func TestCompensationTokenIsCachedAndRefreshed(t *testing.T) {
	const audience = "https://rsoi-lab5.example"
	source, err := NewCompensationTokens("https://tenant.example/", audience, "test-client", "test-secret", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	requests := 0
	source.http.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		requests++
		if r.Method != http.MethodPost || r.URL.String() != "https://tenant.example/oauth/token" {
			t.Errorf("request = %s %s, want POST /oauth/token", r.Method, r.URL)
		}
		if err := r.ParseForm(); err != nil {
			t.Fatal(err)
		}
		for key, want := range map[string]string{
			"grant_type": "client_credentials", "client_id": "test-client", "client_secret": "test-secret",
			"scope": auth.CompensationScope, "audience": audience,
		} {
			if r.PostForm.Get(key) != want {
				t.Errorf("unexpected form value for %s", key)
			}
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(fmt.Sprintf(`{"access_token":"token-%d","token_type":"Bearer","expires_in":3600}`, requests))),
		}, nil
	})
	for _, want := range []string{"token-1", "token-1", "token-2"} {
		if want == "token-2" {
			source.refreshAt = time.Now().Add(-time.Second)
		}
		got, err := source.Token(context.Background())
		if err != nil || got != want {
			t.Fatalf("Token() = %q, %v, want %q", got, err, want)
		}
	}
	if requests != 2 {
		t.Errorf("Auth0 requests = %d, want 2", requests)
	}
}

func TestAuth0RetryableTokenErrors(t *testing.T) {
	for _, status := range []int{http.StatusTooManyRequests, http.StatusServiceUnavailable, http.StatusUnauthorized} {
		source, err := NewCompensationTokens("https://tenant.example/", "api", "client", "secret", time.Second)
		if err != nil {
			t.Fatal(err)
		}
		source.http.Transport = roundTripFunc(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: status, Body: http.NoBody}, nil
		})
		_, err = source.Token(context.Background())
		if err == nil || errors.Is(err, domain.ErrServiceUnavailable) != (status != http.StatusUnauthorized) {
			t.Errorf("status %d returned unexpected error %v", status, err)
		}
	}
}
